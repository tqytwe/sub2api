package service

import (
	"github.com/Wei-Shaw/sub2api/internal/requestledger"

	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/util/responseheaders"
	"github.com/gin-gonic/gin"
	"github.com/imroc/req/v3"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

const (
	openAIImagesGenerationsEndpoint = "/v1/images/generations"
	openAIImagesEditsEndpoint       = "/v1/images/edits"

	openAIImagesGenerationsURL = "https://api.openai.com/v1/images/generations"
	openAIImagesEditsURL       = "https://api.openai.com/v1/images/edits"

	openAIChatGPTStartURL                  = "https://chatgpt.com/"
	openAIChatGPTFilesURL                  = "https://chatgpt.com/backend-api/files"
	openAIImageBackendUserAgent            = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	openAIImageMaxDownloadBytes            = 20 << 20 // 20MB per image download
	openAIImageMaxUploadPartSize           = 20 << 20 // 20MB per multipart upload part
	openAIImagesResponsesMainModel         = "gpt-5.4-mini"
	openAIImagesFanoutCaptureKey           = "openai_images_fanout_capture"
	openAIImagesVerbatimPromptInstructions = "When invoking the image_generation tool, use the user's image prompt verbatim. Do not rewrite, expand, summarize, embellish, translate, normalize punctuation, or add or remove visual details or constraints. Preserve the original language, wording, capitalization, quotes, and punctuation exactly."
)

var (
	ErrImagePromptRequired         = errors.New("prompt is required")
	ErrImageCountOutOfRange        = errors.New("n must be between 1 and 10")
	ErrImageMultiStreamUnsupported = errors.New("streaming multiple images is not supported")
	ErrImageResponseFormatInvalid  = errors.New("response_format must be b64_json or url")
)

// openAIImagesResponsesMainModelValue selects the Responses driver independently
// of the image_generation tool model. An environment override lets operators
// recover from upstream model retirement without rebuilding the gateway.
func openAIImagesResponsesMainModelValue() string {
	if model := strings.TrimSpace(os.Getenv("SUB2API_IMAGES_MAIN_MODEL")); model != "" {
		return model
	}
	return openAIImagesResponsesMainModel
}

type OpenAIImagesCapability string

const (
	OpenAIImagesCapabilityBasic  OpenAIImagesCapability = "images-basic"
	OpenAIImagesCapabilityNative OpenAIImagesCapability = "images-native"
	// Compatible provider models require the API-key Images passthrough path.
	OpenAIImagesCapabilityAPIKey OpenAIImagesCapability = "images-apikey"
)

type OpenAIImagesUpload struct {
	FieldName   string
	FileName    string
	ContentType string
	Data        []byte
	Width       int
	Height      int
}

type OpenAIImagesMultipartFieldTooLargeError struct {
	FieldName  string
	LimitBytes int64
}

func (e *OpenAIImagesMultipartFieldTooLargeError) Error() string {
	if e == nil {
		return "Multipart field exceeds upload limit"
	}
	return fmt.Sprintf(
		"Multipart field %s exceeds %d MiB limit",
		e.FieldName,
		e.LimitBytes/(1024*1024),
	)
}

func readOpenAIImagesMultipartField(part io.Reader, fieldName string) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(part, openAIImageMaxUploadPartSize+1))
	if err != nil {
		return nil, fmt.Errorf("read multipart field %s: %w", fieldName, err)
	}
	if len(data) > openAIImageMaxUploadPartSize {
		return nil, &OpenAIImagesMultipartFieldTooLargeError{
			FieldName:  fieldName,
			LimitBytes: openAIImageMaxUploadPartSize,
		}
	}
	return data, nil
}

type OpenAIImagesRequest struct {
	Endpoint              string
	ContentType           string
	Multipart             bool
	Model                 string
	ExplicitModel         bool
	Prompt                string
	Stream                bool
	N                     int
	Size                  string
	ExplicitSize          bool
	SizeTier              string
	ResponseFormat        string
	Quality               string
	Background            string
	OutputFormat          string
	Moderation            string
	InputFidelity         string
	Style                 string
	Watermark             *bool
	PromptExtend          *bool
	OutputCompression     *int
	PartialImages         *int
	HasMask               bool
	HasNativeOptions      bool
	RequiredCapability    OpenAIImagesCapability
	InputImageURLs        []string
	MaskImageURL          string
	Uploads               []OpenAIImagesUpload
	MaskUpload            *OpenAIImagesUpload
	Body                  []byte
	clientModel           string
	authorizationAccounts []Account
	authorizationLoaded   bool
	bodyHash              string
}

func (r *OpenAIImagesRequest) ModerationBody() []byte {
	if r == nil {
		return nil
	}
	payload := map[string]any{}
	if prompt := strings.TrimSpace(r.Prompt); prompt != "" {
		payload["prompt"] = prompt
	}
	images := r.moderationImages()
	if len(images) > 0 {
		payload["images"] = images
	}
	if len(payload) == 0 {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil
	}
	return body
}

func (r *OpenAIImagesRequest) moderationImages() []map[string]string {
	if r == nil {
		return nil
	}
	images := make([]map[string]string, 0, len(r.InputImageURLs)+len(r.Uploads)+1)
	for _, imageURL := range r.InputImageURLs {
		imageURL = strings.TrimSpace(imageURL)
		if imageURL != "" {
			images = append(images, map[string]string{"image_url": imageURL})
		}
	}
	for _, upload := range r.Uploads {
		if dataURL := upload.ModerationDataURL(); dataURL != "" {
			images = append(images, map[string]string{"image_url": dataURL})
		}
	}
	if maskURL := strings.TrimSpace(r.MaskImageURL); maskURL != "" {
		images = append(images, map[string]string{"image_url": maskURL})
	}
	if r.MaskUpload != nil {
		if dataURL := r.MaskUpload.ModerationDataURL(); dataURL != "" {
			images = append(images, map[string]string{"image_url": dataURL})
		}
	}
	return images
}

func (u OpenAIImagesUpload) ModerationDataURL() string {
	if len(u.Data) == 0 {
		return ""
	}
	contentType := strings.TrimSpace(u.ContentType)
	if contentType == "" {
		contentType = http.DetectContentType(u.Data)
	}
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		return ""
	}
	return fmt.Sprintf("data:%s;base64,%s", contentType, base64.StdEncoding.EncodeToString(u.Data))
}

func (r *OpenAIImagesRequest) IsEdits() bool {
	return r != nil && r.Endpoint == openAIImagesEditsEndpoint
}

func (r *OpenAIImagesRequest) StickySessionSeed() string {
	if r == nil {
		return ""
	}
	parts := []string{
		"openai-images",
		strings.TrimSpace(r.Endpoint),
		strings.TrimSpace(r.Model),
		strings.TrimSpace(r.Size),
		strings.TrimSpace(r.Prompt),
	}
	seed := strings.Join(parts, "|")
	if strings.TrimSpace(r.Prompt) == "" && r.bodyHash != "" {
		seed += "|body=" + r.bodyHash
	}
	return seed
}

func (s *OpenAIGatewayService) ParseOpenAIImagesRequest(c *gin.Context, body []byte) (*OpenAIImagesRequest, error) {
	if c == nil || c.Request == nil {
		return nil, fmt.Errorf("missing request context")
	}
	endpoint := normalizeOpenAIImagesEndpointPath(c.Request.URL.Path)
	if endpoint == "" {
		return nil, fmt.Errorf("unsupported images endpoint")
	}

	contentType := strings.TrimSpace(c.GetHeader("Content-Type"))
	req := &OpenAIImagesRequest{
		Endpoint:    endpoint,
		ContentType: contentType,
		N:           1,
		Body:        body,
	}
	if len(body) > 0 {
		sum := sha256.Sum256(body)
		req.bodyHash = hex.EncodeToString(sum[:8])
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err == nil && strings.EqualFold(mediaType, "multipart/form-data") {
		req.Multipart = true
		if parseErr := parseOpenAIImagesMultipartRequest(body, contentType, req); parseErr != nil {
			return nil, parseErr
		}
	} else {
		if len(body) == 0 {
			return nil, fmt.Errorf("request body is empty")
		}
		if !gjson.ValidBytes(body) {
			return nil, fmt.Errorf("failed to parse request body")
		}
		if parseErr := parseOpenAIImagesJSONRequest(body, req); parseErr != nil {
			return nil, parseErr
		}
	}

	applyOpenAIImagesDefaults(req)
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, ErrImagePromptRequired
	}
	if req.ResponseFormat != "" && req.ResponseFormat != "b64_json" && req.ResponseFormat != "url" {
		return nil, ErrImageResponseFormatInvalid
	}
	// Keep the OpenAI-compatible safety limit for ordinary models. SenseNova U1
	// Fast documents n as an integer without publishing a maximum, so an exact
	// U1 Fast request must be passed through instead of receiving a made-up cap.
	if req.N < 1 || (req.N > 10 && !isSenseNovaU1FastModel(req.Model)) {
		return nil, ErrImageCountOutOfRange
	}
	if req.Stream && req.N > 1 {
		return nil, ErrImageMultiStreamUnsupported
	}
	// Composite middleware preserves multipart bodies, including their public
	// alias. Validate and forward the resolved model without altering uploads.
	if platform, _ := ResolvedTargetPlatformFromContext(c.Request.Context()); platform == PlatformOpenAI {
		if model, ok := ResolvedUpstreamModelFromContext(c.Request.Context()); ok {
			req.Model = model
		}
	}
	if publicModel, ok := RequestedPublicModelFromContext(c.Request.Context()); ok && publicModel != "" {
		req.clientModel = publicModel
	} else {
		req.clientModel = req.Model
	}
	if err := validateOpenAIImagesModel(req.Model); err != nil {
		return nil, err
	}
	// Exact provider model IDs can be validated before any scheduler slot or
	// billing eligibility work. Aliases are validated again after account mapping.
	if err := validateSenseNovaOpenAIImagesRequest(body, req, req.Model); err != nil {
		return nil, err
	}
	req.SizeTier = normalizeOpenAIImageSizeTier(req.Size)
	req.RequiredCapability = classifyOpenAIImagesCapability(req)
	return req, nil
}

func parseOpenAIImagesJSONRequest(body []byte, req *OpenAIImagesRequest) error {
	if modelResult := gjson.GetBytes(body, "model"); modelResult.Exists() {
		req.Model = strings.TrimSpace(modelResult.String())
		req.ExplicitModel = req.Model != ""
	}
	req.Prompt = strings.TrimSpace(gjson.GetBytes(body, "prompt").String())

	if streamResult := gjson.GetBytes(body, "stream"); streamResult.Exists() {
		if streamResult.Type != gjson.True && streamResult.Type != gjson.False {
			return fmt.Errorf("invalid stream field type")
		}
		req.Stream = streamResult.Bool()
	}

	if nResult := gjson.GetBytes(body, "n"); nResult.Exists() {
		if nResult.Type != gjson.Number {
			return fmt.Errorf("invalid n field type")
		}
		if nResult.Num != math.Trunc(nResult.Num) {
			return fmt.Errorf("n must be an integer")
		}
		req.N = int(nResult.Int())
	}

	if sizeResult := gjson.GetBytes(body, "size"); sizeResult.Exists() {
		req.Size = strings.TrimSpace(sizeResult.String())
		req.ExplicitSize = req.Size != ""
	}
	req.ResponseFormat = strings.ToLower(strings.TrimSpace(gjson.GetBytes(body, "response_format").String()))
	req.Quality = strings.TrimSpace(gjson.GetBytes(body, "quality").String())
	req.Background = strings.TrimSpace(gjson.GetBytes(body, "background").String())
	req.OutputFormat = strings.TrimSpace(gjson.GetBytes(body, "output_format").String())
	req.Moderation = strings.TrimSpace(gjson.GetBytes(body, "moderation").String())
	req.InputFidelity = strings.TrimSpace(gjson.GetBytes(body, "input_fidelity").String())
	req.Style = strings.TrimSpace(gjson.GetBytes(body, "style").String())
	if watermark := gjson.GetBytes(body, "watermark"); watermark.Exists() {
		if watermark.Type != gjson.True && watermark.Type != gjson.False {
			return fmt.Errorf("invalid watermark field type")
		}
		value := watermark.Bool()
		req.Watermark = &value
	}
	if promptExtend := gjson.GetBytes(body, "prompt_extend"); promptExtend.Exists() {
		if promptExtend.Type != gjson.True && promptExtend.Type != gjson.False {
			return fmt.Errorf("invalid prompt_extend field type")
		}
		value := promptExtend.Bool()
		req.PromptExtend = &value
	}
	req.HasMask = gjson.GetBytes(body, "mask").Exists()
	if outputCompression := gjson.GetBytes(body, "output_compression"); outputCompression.Exists() {
		if outputCompression.Type != gjson.Number {
			return fmt.Errorf("invalid output_compression field type")
		}
		v := int(outputCompression.Int())
		req.OutputCompression = &v
	}
	if partialImages := gjson.GetBytes(body, "partial_images"); partialImages.Exists() {
		if partialImages.Type != gjson.Number {
			return fmt.Errorf("invalid partial_images field type")
		}
		v := int(partialImages.Int())
		req.PartialImages = &v
	}
	if req.IsEdits() {
		images := gjson.GetBytes(body, "images")
		if images.Exists() {
			if !images.IsArray() {
				return fmt.Errorf("invalid images field type")
			}
			for _, item := range images.Array() {
				if imageURL := strings.TrimSpace(item.Get("image_url").String()); imageURL != "" {
					req.InputImageURLs = append(req.InputImageURLs, imageURL)
					continue
				}
				if item.Get("file_id").Exists() {
					return fmt.Errorf("images[].file_id is not supported (use images[].image_url instead)")
				}
			}
		}
		if maskImageURL := strings.TrimSpace(gjson.GetBytes(body, "mask.image_url").String()); maskImageURL != "" {
			req.MaskImageURL = maskImageURL
			req.HasMask = true
		}
		if gjson.GetBytes(body, "mask.file_id").Exists() {
			return fmt.Errorf("mask.file_id is not supported (use mask.image_url instead)")
		}
		if len(req.InputImageURLs) == 0 {
			return fmt.Errorf("images[].image_url is required")
		}
	}
	req.HasNativeOptions = hasOpenAINativeImageOptions(func(path string) bool {
		return gjson.GetBytes(body, path).Exists()
	})
	return nil
}

func parseOpenAIImagesMultipartRequest(body []byte, contentType string, req *OpenAIImagesRequest) error {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return fmt.Errorf("invalid multipart content-type: %w", err)
	}
	boundary := strings.TrimSpace(params["boundary"])
	if boundary == "" {
		return fmt.Errorf("multipart boundary is required")
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("read multipart body: %w", err)
		}
		name := strings.TrimSpace(part.FormName())
		if name == "" {
			_ = part.Close()
			continue
		}

		data, err := readOpenAIImagesMultipartField(part, name)
		_ = part.Close()
		if err != nil {
			return err
		}

		fileName := strings.TrimSpace(part.FileName())
		if fileName != "" {
			partContentType := strings.TrimSpace(part.Header.Get("Content-Type"))
			if name == "mask" && len(data) > 0 {
				req.HasMask = true
				width, height := parseOpenAIImageDimensions(part.Header)
				maskUpload := OpenAIImagesUpload{
					FieldName:   name,
					FileName:    fileName,
					ContentType: partContentType,
					Data:        data,
					Width:       width,
					Height:      height,
				}
				req.MaskUpload = &maskUpload
			}
			if name == "image" || strings.HasPrefix(name, "image[") {
				width, height := parseOpenAIImageDimensions(part.Header)
				req.Uploads = append(req.Uploads, OpenAIImagesUpload{
					FieldName:   name,
					FileName:    fileName,
					ContentType: partContentType,
					Data:        data,
					Width:       width,
					Height:      height,
				})
			}
			continue
		}

		value := strings.TrimSpace(string(data))
		switch name {
		case "model":
			req.Model = value
			req.ExplicitModel = value != ""
		case "prompt":
			req.Prompt = value
		case "size":
			req.Size = value
			req.ExplicitSize = value != ""
		case "response_format":
			req.ResponseFormat = strings.ToLower(value)
		case "stream":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid stream field value")
			}
			req.Stream = parsed
		case "n":
			n, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("n must be an integer")
			}
			req.N = n
		case "quality":
			req.Quality = value
			req.HasNativeOptions = true
		case "background":
			req.Background = value
			req.HasNativeOptions = true
		case "output_format":
			req.OutputFormat = value
			req.HasNativeOptions = true
		case "moderation":
			req.Moderation = value
			req.HasNativeOptions = true
		case "input_fidelity":
			req.InputFidelity = value
			req.HasNativeOptions = true
		case "style":
			req.Style = value
			req.HasNativeOptions = true
		case "watermark":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid watermark field value")
			}
			req.Watermark = &parsed
		case "prompt_extend":
			parsed, err := strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid prompt_extend field value")
			}
			req.PromptExtend = &parsed
		case "output_compression":
			n, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("invalid output_compression field value")
			}
			req.OutputCompression = &n
			req.HasNativeOptions = true
		case "partial_images":
			n, err := strconv.Atoi(value)
			if err != nil {
				return fmt.Errorf("invalid partial_images field value")
			}
			req.PartialImages = &n
			req.HasNativeOptions = true
		default:
			if isOpenAINativeImageOption(name) && value != "" {
				req.HasNativeOptions = true
			}
		}
	}

	if len(req.Uploads) == 0 && req.IsEdits() {
		return fmt.Errorf("image file is required")
	}
	return nil
}

func parseOpenAIImageDimensions(_ textproto.MIMEHeader) (int, int) {
	return 0, 0
}

func applyOpenAIImagesDefaults(req *OpenAIImagesRequest) {
	if req == nil {
		return
	}
	if strings.TrimSpace(req.Model) != "" {
		req.Model = strings.TrimSpace(req.Model)
		return
	}
	req.Model = "gpt-image-2"
}

func isOpenAIImageGenerationModel(model string) bool {
	return IsGPTImageGenerationModel(model) ||
		isGrokImageGenerationModel(model) ||
		isRegisteredOpenAICompatibleImageModel(model)
}

// IsGPTImageGenerationModel identifies the GPT native image-generation model family.
func IsGPTImageGenerationModel(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(model, "gpt-image-")
}

func isGrokImageGenerationModel(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	return model == "grok-imagine" ||
		model == "grok-imagine-edit" ||
		strings.HasPrefix(model, "grok-imagine-image")
}

func validateOpenAIImagesModel(model string) error {
	model = strings.TrimSpace(model)
	if isOpenAIImagesEndpointModel(model) || isGeminiOpenAICompatibleImageModel(model) {
		return nil
	}
	if model == "" {
		return fmt.Errorf("images endpoint requires an image model")
	}
	return fmt.Errorf("images endpoint requires an image model, got %q", model)
}

// validateOpenAIImagesNativeModel fences OAuth/setup-token accounts: Gemini
// image models are only served through API-key generateContent translation.
func validateOpenAIImagesNativeModel(model string) error {
	if isGeminiOpenAICompatibleImageModel(model) {
		return fmt.Errorf("images endpoint requires an image model, got %q", strings.TrimSpace(model))
	}
	return validateOpenAIImagesModel(model)
}

func isOpenAIImagesEndpointModel(model string) bool {
	if isOpenAIImageGenerationModel(model) {
		return true
	}
	capability, ok := ResolveImageStudioModelCapability(model)
	return ok && capability.Platform == PlatformOpenAI
}

// isGeminiOpenAICompatibleImageModel covers registered Image Studio Gemini
// models plus upstream's gemini-*-image naming rule. Matching models are
// translated to native generateContent on API-key accounts only.
func isGeminiOpenAICompatibleImageModel(model string) bool {
	if isGeminiCompatibleImageModel(model) {
		return true
	}
	capability, ok := ResolveImageStudioModelCapability(model)
	return ok && capability.Platform == PlatformGemini
}

// Keep this separate from isOpenAIImageGenerationModel: that predicate also
// drives native Responses tool conversion, pricing and rate-limit policy.
func isGeminiCompatibleImageModel(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	return strings.HasPrefix(model, "gemini-") &&
		(strings.HasSuffix(model, "-image") || strings.Contains(model, "-image-"))
}

func validateCompatibleImagesModel(model string) error {
	if isGeminiCompatibleImageModel(model) {
		return nil
	}
	return validateOpenAIImagesModel(model)
}

// RequiredCapabilityForModel also applies the API-key-only fence when channel
// mapping introduces a compatible provider model after request parsing.
func (req *OpenAIImagesRequest) RequiredCapabilityForModel(model string) OpenAIImagesCapability {
	if isGeminiCompatibleImageModel(model) || (strings.TrimSpace(model) != "" && validateCompatibleImagesModel(model) != nil) {
		return OpenAIImagesCapabilityAPIKey
	}
	return req.RequiredCapability
}

func normalizeOpenAIImagesEndpointPath(path string) string {
	trimmed := strings.TrimSpace(path)
	switch {
	case strings.Contains(trimmed, "/images/generations"):
		return openAIImagesGenerationsEndpoint
	case strings.Contains(trimmed, "/images/edits"):
		return openAIImagesEditsEndpoint
	default:
		return ""
	}
}

func classifyOpenAIImagesCapability(req *OpenAIImagesRequest) OpenAIImagesCapability {
	if req == nil {
		return OpenAIImagesCapabilityNative
	}
	if isGeminiOpenAICompatibleImageModel(req.Model) {
		return OpenAIImagesCapabilityAPIKey
	}
	if req.ExplicitModel || req.ExplicitSize {
		return OpenAIImagesCapabilityNative
	}
	model := strings.ToLower(strings.TrimSpace(req.Model))
	if !strings.HasPrefix(model, "gpt-image-") {
		return OpenAIImagesCapabilityNative
	}
	if req.Stream || req.N != 1 || req.HasMask || req.HasNativeOptions {
		return OpenAIImagesCapabilityNative
	}
	if req.IsEdits() && !req.Multipart {
		return OpenAIImagesCapabilityNative
	}
	if req.ResponseFormat != "" && req.ResponseFormat != "b64_json" {
		return OpenAIImagesCapabilityNative
	}
	return OpenAIImagesCapabilityBasic
}

func hasOpenAINativeImageOptions(exists func(path string) bool) bool {
	for _, path := range []string{
		"background",
		"quality",
		"style",
		"output_format",
		"output_compression",
		"moderation",
		"input_fidelity",
		"partial_images",
	} {
		if exists(path) {
			return true
		}
	}
	return false
}

func isOpenAINativeImageOption(name string) bool {
	switch strings.TrimSpace(strings.ToLower(name)) {
	case "background", "quality", "style", "output_format", "output_compression", "moderation", "input_fidelity", "partial_images":
		return true
	default:
		return false
	}
}

func normalizeOpenAIImageSizeTier(size string) string {
	return NormalizeImageBillingTierOrDefault(size)
}

func (s *OpenAIGatewayService) ForwardImages(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *OpenAIImagesRequest,
	channelMappedModel string,
) (*OpenAIForwardResult, error) {
	if err := CheckUpstreamModeration(ctx, c, account); err != nil {
		return nil, err
	}
	if parsed == nil {
		return nil, fmt.Errorf("parsed images request is required")
	}
	if _, ok := ctx.Value(imageBillingModelKey{}).(ChannelUsageFields); !ok {
		ctx = WithImageBillingModel(ctx, ChannelUsageFields{
			OriginalModel: parsed.Model, ChannelMappedModel: channelMappedModel,
			ChannelMappingApplied: channelMappedModel != "" && channelMappedModel != parsed.Model,
		})
	}
	if parsed.Stream && strings.EqualFold(strings.TrimSpace(parsed.ResponseFormat), "url") {
		if !s.OpenAIImageResultStorageReady() {
			writeOpenAIImageResultStorageError(c)
			return nil, ErrOpenAIImageResultStorageUnavailable
		}
		if _, ok := openAIImageResultOwner(c); !ok {
			writeOpenAIImageResultStorageError(c)
			return nil, ErrOpenAIImageResultStorageUnavailable
		}
	}
	if shouldFanOutOpenAIImages(account, parsed, channelMappedModel) {
		return s.forwardOpenAIImagesFanout(ctx, c, account, body, parsed, channelMappedModel)
	}
	return s.forwardOpenAIImagesOnce(ctx, c, account, body, parsed, channelMappedModel)
}

func (s *OpenAIGatewayService) forwardOpenAIImagesOnce(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *OpenAIImagesRequest,
	channelMappedModel string,
) (*OpenAIForwardResult, error) {
	switch account.Type {
	case AccountTypeAPIKey:
		return s.forwardOpenAIImagesAPIKey(ctx, c, account, body, parsed, channelMappedModel)
	case AccountTypeOAuth, AccountTypeSetupToken:
		return s.forwardOpenAIImagesOAuth(ctx, c, account, parsed, channelMappedModel)
	default:
		return nil, fmt.Errorf("unsupported account type: %s", account.Type)
	}
}

func shouldFanOutOpenAIImages(account *Account, parsed *OpenAIImagesRequest, channelMappedModel string) bool {
	if account == nil || parsed == nil || parsed.Stream || parsed.N <= 1 {
		return false
	}
	if account.Type == AccountTypeOAuth {
		return true
	}
	if account.Type != AccountTypeAPIKey {
		return false
	}
	requestModel := strings.TrimSpace(parsed.Model)
	if mapped := strings.TrimSpace(channelMappedModel); mapped != "" {
		requestModel = mapped
	}
	upstreamModel := account.GetMappedModel(requestModel)
	return isGeminiOpenAICompatibleImageModel(upstreamModel) ||
		adaptedImageModelRequiresOutputFanout(upstreamModel)
}

func (s *OpenAIGatewayService) forwardOpenAIImagesFanout(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *OpenAIImagesRequest,
	channelMappedModel string,
) (*OpenAIForwardResult, error) {
	startedAt := time.Now()
	requestedN := parsed.N
	var (
		aggregate       *OpenAIForwardResult
		aggregateBody   map[string]any
		aggregateData   []any
		lastErr         error
		lastRecorder    *httptest.ResponseRecorder
		successRecorder *httptest.ResponseRecorder
		usageComplete   = true
	)

	for i := 0; i < requestedN; i++ {
		single := *parsed
		single.N = 1
		child, recorder := newOpenAIImagesFanoutContext(c)
		result, err := s.forwardOpenAIImagesOnce(ctx, child, account, body, &single, channelMappedModel)
		if err != nil {
			lastErr = err
			lastRecorder = recorder
			continue
		}
		var response map[string]any
		if recorder.Code < http.StatusOK || recorder.Code >= http.StatusMultipleChoices ||
			json.Unmarshal(bytes.TrimSpace(recorder.Body.Bytes()), &response) != nil {
			lastErr = fmt.Errorf("upstream returned an invalid image response")
			lastRecorder = recorder
			continue
		}
		data, ok := response["data"].([]any)
		if !ok || len(data) == 0 {
			lastErr = fmt.Errorf("upstream did not return image output")
			lastRecorder = recorder
			continue
		}
		var item map[string]any
		for _, rawItem := range data {
			if candidate, valid := rawItem.(map[string]any); valid {
				item = candidate
				break
			}
		}
		if item == nil {
			lastErr = fmt.Errorf("upstream returned an invalid image output")
			lastRecorder = recorder
			continue
		}

		if aggregate == nil {
			aggregate = cloneOpenAIForwardResult(result)
			aggregate.Usage = OpenAIUsage{}
			aggregate.ImageCount = 0
			aggregate.ImageOutputSizes = nil
			aggregateBody = response
			successRecorder = recorder
		}
		if result != nil {
			addOpenAIImagesUsage(&aggregate.Usage, result.Usage)
			if aggregate.RequestID == "" {
				aggregate.RequestID = result.RequestID
			}
			if aggregate.UpstreamModel == "" {
				aggregate.UpstreamModel = result.UpstreamModel
			}
		} else {
			usageComplete = false
		}
		if _, ok := response["usage"]; !ok {
			usageComplete = false
		}
		aggregate.ImageCount++
		size := normalizeOpenAIImageResponseItem(item, response)
		if size != "" {
			aggregate.ImageOutputSizes = append(aggregate.ImageOutputSizes, size)
		}
		aggregateData = append(aggregateData, item)
	}

	if aggregate == nil || len(aggregateData) == 0 {
		if lastRecorder != nil && lastRecorder.Code >= http.StatusBadRequest && lastRecorder.Body.Len() > 0 {
			copyHTTPHeaders(c.Writer.Header(), lastRecorder.Header())
			contentType := lastRecorder.Header().Get("Content-Type")
			if contentType == "" {
				contentType = "application/json; charset=utf-8"
			}
			c.Data(lastRecorder.Code, contentType, lastRecorder.Body.Bytes())
		}
		if lastErr == nil {
			lastErr = fmt.Errorf("all image generation requests failed")
		}
		return nil, lastErr
	}

	aggregate.Duration = time.Since(startedAt)
	aggregateBody["data"] = aggregateData
	aggregateBody["requested_n"] = requestedN
	aggregateBody["completed_n"] = len(aggregateData)
	aggregateBody["failed_n"] = max(0, requestedN-len(aggregateData))
	aggregateBody["requested_size"] = parsed.Size
	aggregateBody["model"] = parsed.Model
	aggregateBody["upstream_model"] = aggregate.UpstreamModel
	if usageComplete {
		aggregateBody["usage"] = openAIImagesUsageResponse(aggregate.Usage)
	} else {
		delete(aggregateBody, "usage")
	}
	if len(aggregate.ImageOutputSizes) > 0 {
		aggregateBody["size"] = aggregate.ImageOutputSizes[0]
	}
	responseBody, err := json.Marshal(aggregateBody)
	if err != nil {
		return nil, err
	}
	responseBody, err = s.rewriteOpenAIImagesURLResponse(c, parsed, responseBody)
	if err != nil {
		return aggregate, err
	}
	if rewrittenSizes := collectOpenAIResponseImageOutputSizesFromJSONBytes(responseBody); len(rewrittenSizes) > 0 {
		aggregate.ImageOutputSizes = rewrittenSizes
	}
	if successRecorder != nil {
		copyHTTPHeaders(c.Writer.Header(), successRecorder.Header())
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", responseBody)
	return aggregate, nil
}

func newOpenAIImagesFanoutContext(c *gin.Context) (*gin.Context, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	child := c.Copy()
	recorderContext, _ := gin.CreateTestContext(recorder)
	child.Writer = recorderContext.Writer
	child.Set(openAIImagesFanoutCaptureKey, true)
	return child, recorder
}

func cloneOpenAIForwardResult(result *OpenAIForwardResult) *OpenAIForwardResult {
	if result == nil {
		return &OpenAIForwardResult{}
	}
	cloned := *result
	if result.ResponseHeaders != nil {
		cloned.ResponseHeaders = result.ResponseHeaders.Clone()
	}
	return &cloned
}

func addOpenAIImagesUsage(dst *OpenAIUsage, src OpenAIUsage) {
	if dst == nil {
		return
	}
	dst.InputTokens += src.InputTokens
	dst.ImageInputTokens += src.ImageInputTokens
	dst.OutputTokens += src.OutputTokens
	dst.CacheCreationInputTokens += src.CacheCreationInputTokens
	dst.CacheReadInputTokens += src.CacheReadInputTokens
	dst.ImageOutputTokens += src.ImageOutputTokens
}

func normalizeOpenAIImageResponseItem(item map[string]any, response map[string]any) string {
	if item == nil {
		return ""
	}
	size := ""
	for _, field := range []string{"b64_json", "url"} {
		if encoded, ok := item[field].(string); ok {
			size = detectOpenAIImageResultSize(encoded)
			if size != "" {
				break
			}
		}
	}
	if size == "" {
		size, _ = item["size"].(string)
		size = strings.TrimSpace(size)
	}
	if size == "" {
		if responseSize, ok := response["size"].(string); ok {
			size = strings.TrimSpace(responseSize)
		}
	}
	if size != "" {
		item["size"] = size
	}
	return size
}

func openAIImagesUsageResponse(usage OpenAIUsage) map[string]any {
	out := map[string]any{
		"input_tokens":  usage.InputTokens,
		"output_tokens": usage.OutputTokens,
	}
	if usage.ImageInputTokens > 0 {
		out["image_input_tokens"] = usage.ImageInputTokens
	}
	if usage.CacheCreationInputTokens > 0 {
		out["cache_creation_input_tokens"] = usage.CacheCreationInputTokens
	}
	if usage.CacheReadInputTokens > 0 {
		out["cache_read_input_tokens"] = usage.CacheReadInputTokens
	}
	if usage.ImageOutputTokens > 0 {
		out["output_tokens_details"] = map[string]any{"image_tokens": usage.ImageOutputTokens}
	}
	return out
}

func copyHTTPHeaders(dst, src http.Header) {
	for key, values := range src {
		dst.Del(key)
		for _, value := range values {
			dst.Add(key, value)
		}
	}
}

func (s *OpenAIGatewayService) rewriteOpenAIImagesURLResponse(
	c *gin.Context,
	parsed *OpenAIImagesRequest,
	body []byte,
) ([]byte, error) {
	if parsed == nil || !strings.EqualFold(strings.TrimSpace(parsed.ResponseFormat), "url") {
		return body, nil
	}
	if capture, _ := c.Get(openAIImagesFanoutCaptureKey); capture == true {
		return body, nil
	}
	if !s.OpenAIImageResultStorageReady() {
		writeOpenAIImageResultStorageError(c)
		return nil, ErrOpenAIImageResultStorageUnavailable
	}
	owner, ok := openAIImageResultOwner(c)
	if !ok {
		writeOpenAIImageResultStorageError(c)
		return nil, ErrOpenAIImageResultStorageUnavailable
	}
	rewritten, err := s.openAIImageResults.Rewrite(
		c.Request.Context(),
		owner,
		c.Request.URL.Path,
		body,
	)
	if err != nil {
		writeOpenAIImageResultStorageError(c)
		return nil, ErrOpenAIImageResultStorageUnavailable
	}
	return rewritten, nil
}

func writeOpenAIImageResultStorageError(c *gin.Context) {
	if c == nil || c.Writer == nil || c.Writer.Written() {
		return
	}
	c.JSON(http.StatusServiceUnavailable, gin.H{
		"error": gin.H{
			"type":    "api_error",
			"code":    "IMAGE_RESULT_STORAGE_UNAVAILABLE",
			"message": "image result storage is unavailable",
		},
	})
}

func openAIImageResultOwner(c *gin.Context) (ImageTaskOwner, bool) {
	if c == nil {
		return ImageTaskOwner{}, false
	}
	apiKeyValue, exists := c.Get("api_key")
	apiKey, ok := apiKeyValue.(*APIKey)
	if !exists || !ok || apiKey == nil || apiKey.ID <= 0 || apiKey.UserID <= 0 {
		return ImageTaskOwner{}, false
	}
	return ImageTaskOwner{UserID: apiKey.UserID, APIKeyID: apiKey.ID}, true
}

func (s *OpenAIGatewayService) forwardOpenAIImagesAPIKey(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	parsed *OpenAIImagesRequest,
	channelMappedModel string,
) (*OpenAIForwardResult, error) {
	startTime := time.Now()
	requestModel := strings.TrimSpace(parsed.Model)
	if mapped := strings.TrimSpace(channelMappedModel); mapped != "" {
		requestModel = mapped
	}
	upstreamModel := account.GetMappedModel(requestModel)
	if isGeminiOpenAICompatibleImageModel(upstreamModel) {
		return s.forwardOpenAICompatibleGeminiImageAPIKey(ctx, c, account, parsed, requestModel, upstreamModel)
	}
	if err := validateOpenAIImagesModel(requestModel); err != nil {
		return nil, err
	}
	if err := validateOpenAIImagesModel(upstreamModel); err != nil {
		return nil, err
	}
	SetOpsUpstreamModel(c, upstreamModel)
	logger.LegacyPrintf(
		"service.openai_gateway",
		"[OpenAI] Images request routing request_model=%s upstream_model=%s endpoint=%s account_type=%s",
		strings.TrimSpace(parsed.Model),
		upstreamModel,
		parsed.Endpoint,
		account.Type,
	)
	forwardBody, forwardContentType, handled, err := rewriteAdaptedOpenAIImagesBody(body, parsed.ContentType, parsed, upstreamModel)
	if err != nil {
		return nil, err
	}
	if !handled {
		forwardBody, forwardContentType, err = rewriteOpenAIImagesModel(body, parsed.ContentType, upstreamModel)
	}
	if err != nil {
		return nil, err
	}
	// 生图是长耗时、上游侧已产生实际成本的操作：客户端中途断开不应连带取消上游请求。
	// detachStreamUpstreamContext 在非流式时原样返回请求 context，于是客户端一断开
	// 就把已经在出图的上游调用打断成 context canceled，网关记 502、不扣费，而上游那边
	// 图已经生成并计费。同一端点的 OAuth 分支 forwardOpenAIImagesOAuth 以及 Grok 媒体
	// 路径本来就无条件脱钩，这里对齐；上游侧仍由 ResponseHeaderTimeout 兜底。
	upstreamCtx, releaseUpstreamCtx := detachUpstreamContext(ctx)
	defer releaseUpstreamCtx()

	token, _, err := s.GetAccessToken(upstreamCtx, account)
	if err != nil {
		return nil, err
	}
	upstreamReq, err := s.buildOpenAIImagesRequest(upstreamCtx, c, account, forwardBody, forwardContentType, token, parsed.Endpoint)
	if err != nil {
		return nil, err
	}

	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	upstreamStart := time.Now()
	resp, err := s.doOpenAIUpstream(upstreamReq, proxyURL, account)
	SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(upstreamStart).Milliseconds())
	if err != nil {
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		setOpsUpstreamError(c, 0, safeErr, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			LedgerReceipt:      requestledger.ErrorReceipt(err),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: 0,
			UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
			Kind:               "request_error",
			Message:            safeErr,
		})
		return nil, fmt.Errorf("upstream request failed: %s", safeErr)
	}
	if resp.StatusCode >= 400 {
		respBody := s.readUpstreamErrorBody(resp)
		_ = resp.Body.Close()
		respBody = s.redactAgentIdentitySensitiveBody(upstreamCtx, account, respBody)
		resp.Body = io.NopCloser(bytes.NewReader(respBody))
		upstreamMsg := strings.TrimSpace(extractUpstreamErrorMessage(respBody))
		upstreamMsg = sanitizeUpstreamErrorMessage(upstreamMsg)
		if isOpenAIImagesInsufficientBalance(respBody) {
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				LedgerReceipt:      requestledger.ResponseReceipt(resp),
				ProxyID:            opsUpstreamProxyID(account),
				ProxyName:          opsUpstreamProxyName(account),
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
				Kind:               "failover",
				Message:            OpenAIImagesInsufficientBalanceMessage,
			})
			s.coolOpenAIImagesInsufficientBalance(upstreamCtx, account)
			return nil, newOpenAIImagesInsufficientBalanceFailoverError(resp.StatusCode, resp.Header, respBody)
		}
		if s.shouldFailoverOpenAIUpstreamResponse(account, resp.StatusCode, upstreamMsg, respBody) {
			appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
				LedgerReceipt:      requestledger.ResponseReceipt(resp),
				Platform:           account.Platform,
				AccountID:          account.ID,
				AccountName:        account.Name,
				UpstreamStatusCode: resp.StatusCode,
				UpstreamRequestID:  resp.Header.Get("x-request-id"),
				UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
				Kind:               "failover",
				Message:            upstreamMsg,
			})
			shouldDisable := s.handleFailoverSideEffects(upstreamCtx, resp, account, respBody, upstreamModel)
			retryableOnSameAccount := !shouldDisable && account.IsPoolMode() && account.IsPoolModeRetryableStatus(resp.StatusCode)
			if account.IsOpenAIOAuthLike() && resp.StatusCode == http.StatusTooManyRequests {
				return nil, s.newOpenAIAccountFailoverError(account, resp.StatusCode, resp.Header, respBody, upstreamMsg, shouldDisable, retryableOnSameAccount)
			}
			if isOpenAIHTTPUpstreamAccessStateError(resp.StatusCode, upstreamMsg, respBody) {
				return nil, newOpenAIUpstreamFailoverError(resp.StatusCode, resp.Header, respBody, upstreamMsg, retryableOnSameAccount)
			}
			return nil, &UpstreamFailoverError{StatusCode: resp.StatusCode, ResponseBody: respBody, RetryableOnSameAccount: retryableOnSameAccount}
		}
		return s.handleOpenAIImagesErrorResponse(upstreamCtx, resp, c, account, upstreamModel)
	}
	defer func() { _ = resp.Body.Close() }()

	var usage OpenAIUsage
	var firstTokenMs *int
	if parsed.Stream && isEventStreamResponse(resp.Header) {
		streamUsage, streamCount, streamSizes, ttft, err := s.handleOpenAIImagesStreamingResponse(resp, c, startTime, parsed, false)
		if err != nil {
			if streamCount > 0 {
				return &OpenAIForwardResult{
					RequestID:        resp.Header.Get("x-request-id"),
					Usage:            streamUsage,
					Model:            requestModel,
					UpstreamModel:    upstreamModel,
					Stream:           parsed.Stream,
					ResponseHeaders:  resp.Header.Clone(),
					Duration:         time.Since(startTime),
					FirstTokenMs:     ttft,
					ImageCount:       streamCount,
					ImageSize:        parsed.SizeTier,
					ImageInputSize:   parsed.Size,
					ImageOutputSizes: streamSizes,
				}, err
			}
			return nil, err
		}
		usage = streamUsage
		imageCount := s.resolveOpenAIImagesBillingCount(upstreamCtx, c, requestModel, upstreamModel, streamCount, 0)
		imageOutputSizes := streamSizes
		firstTokenMs = ttft
		return &OpenAIForwardResult{
			RequestID:        resp.Header.Get("x-request-id"),
			Usage:            usage,
			Model:            requestModel,
			UpstreamModel:    upstreamModel,
			Stream:           parsed.Stream,
			ResponseHeaders:  resp.Header.Clone(),
			Duration:         time.Since(startTime),
			FirstTokenMs:     firstTokenMs,
			ImageCount:       imageCount,
			ImageSize:        parsed.SizeTier,
			ImageInputSize:   parsed.Size,
			ImageOutputSizes: imageOutputSizes,
		}, nil
	} else {
		nonStreamUsage, nonStreamCount, nonStreamSizes, err := s.handleOpenAIImagesNonStreamingResponse(
			upstreamCtx,
			resp,
			c,
			account,
			parsed,
			requestModel,
			upstreamModel,
		)
		if err != nil {
			if nonStreamCount > 0 || s.requiresObservedOpenAIImages(upstreamCtx, c, requestModel, upstreamModel) {
				return &OpenAIForwardResult{
					RequestID:        resp.Header.Get("x-request-id"),
					Usage:            nonStreamUsage,
					Model:            requestModel,
					UpstreamModel:    upstreamModel,
					Stream:           parsed.Stream,
					ResponseHeaders:  resp.Header.Clone(),
					Duration:         time.Since(startTime),
					ImageCount:       nonStreamCount,
					ImageSize:        parsed.SizeTier,
					ImageInputSize:   parsed.Size,
					ImageOutputSizes: nonStreamSizes,
				}, err
			}
			return nil, err
		}
		usage = nonStreamUsage
		imageCount := s.resolveOpenAIImagesBillingCount(upstreamCtx, c, requestModel, upstreamModel, nonStreamCount, parsed.N)
		return &OpenAIForwardResult{
			RequestID:        resp.Header.Get("x-request-id"),
			Usage:            usage,
			Model:            requestModel,
			UpstreamModel:    upstreamModel,
			Stream:           parsed.Stream,
			ResponseHeaders:  resp.Header.Clone(),
			Duration:         time.Since(startTime),
			FirstTokenMs:     firstTokenMs,
			ImageCount:       imageCount,
			ImageSize:        parsed.SizeTier,
			ImageInputSize:   parsed.Size,
			ImageOutputSizes: nonStreamSizes,
		}, nil
	}
}

func (s *OpenAIGatewayService) forwardOpenAICompatibleGeminiImageAPIKey(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	parsed *OpenAIImagesRequest,
	requestModel string,
	upstreamModel string,
) (*OpenAIForwardResult, error) {
	startTime := time.Now()
	if parsed == nil {
		return nil, fmt.Errorf("parsed images request is required")
	}
	upstreamBody, err := buildOpenAICompatibleGeminiImageBody(ctx, parsed)
	if err != nil {
		return nil, err
	}
	upstreamCtx, releaseUpstreamCtx := detachStreamUpstreamContext(ctx, false)
	defer releaseUpstreamCtx()

	token, _, err := s.GetAccessToken(upstreamCtx, account)
	if err != nil {
		return nil, err
	}
	upstreamReq, err := s.buildOpenAICompatibleGeminiImageRequest(upstreamCtx, c, account, upstreamBody, token, upstreamModel)
	if err != nil {
		return nil, err
	}
	proxyURL := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxyURL = account.Proxy.URL()
	}
	upstreamStart := time.Now()
	resp, err := s.httpUpstream.Do(upstreamReq, proxyURL, account.ID, account.Concurrency)
	SetOpsLatencyMs(c, OpsUpstreamLatencyMsKey, time.Since(upstreamStart).Milliseconds())
	if err != nil {
		safeErr := sanitizeUpstreamErrorMessage(err.Error())
		setOpsUpstreamError(c, 0, safeErr, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			LedgerReceipt:      requestledger.ErrorReceipt(err),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: 0,
			UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
			Kind:               "request_error",
			Message:            safeErr,
		})
		return nil, fmt.Errorf("upstream request failed: %s", safeErr)
	}
	if resp.StatusCode >= 400 {
		respBody := s.readUpstreamErrorBody(resp)
		_ = resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(respBody))
		upstreamMsg := sanitizeUpstreamErrorMessage(strings.TrimSpace(extractUpstreamErrorMessage(respBody)))
		setOpsUpstreamError(c, resp.StatusCode, upstreamMsg, "")
		appendOpsUpstreamError(c, OpsUpstreamErrorEvent{
			LedgerReceipt:      requestledger.ResponseReceipt(resp),
			Platform:           account.Platform,
			AccountID:          account.ID,
			AccountName:        account.Name,
			UpstreamStatusCode: resp.StatusCode,
			UpstreamRequestID:  resp.Header.Get("x-request-id"),
			UpstreamURL:        safeUpstreamURL(upstreamReq.URL.String()),
			Kind:               "error",
			Message:            upstreamMsg,
		})
		return s.handleOpenAIImagesErrorResponse(upstreamCtx, resp, c, account, upstreamModel)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read gemini image response: %w", err)
	}
	openAIRespBody, _, err := convertGeminiNativeImageResponseToOpenAIImages(respBody)
	if err != nil {
		return nil, err
	}
	openAIRespBody, imageCount, imageOutputSizes, err := decorateOpenAIImagesResponseBody(
		openAIRespBody,
		parsed,
		strings.TrimSpace(parsed.Model),
		upstreamModel,
	)
	if err != nil {
		return nil, err
	}
	result := &OpenAIForwardResult{
		RequestID:        resp.Header.Get("x-request-id"),
		Usage:            OpenAIUsage{},
		Model:            requestModel,
		UpstreamModel:    upstreamModel,
		UpstreamEndpoint: openAICompatibleGeminiImageEndpoint(upstreamModel),
		Stream:           false,
		ResponseHeaders:  resp.Header.Clone(),
		Duration:         time.Since(startTime),
		ImageCount:       imageCount,
		ImageSize:        parsed.SizeTier,
		ImageInputSize:   parsed.Size,
		ImageOutputSizes: imageOutputSizes,
	}
	openAIRespBody, err = s.rewriteOpenAIImagesURLResponse(c, parsed, openAIRespBody)
	if err != nil {
		return result, err
	}
	if rewrittenSizes := collectOpenAIResponseImageOutputSizesFromJSONBytes(openAIRespBody); len(rewrittenSizes) > 0 {
		result.ImageOutputSizes = rewrittenSizes
	}
	responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	c.Data(http.StatusOK, "application/json", openAIRespBody)
	return result, nil
}

func (s *OpenAIGatewayService) buildOpenAICompatibleGeminiImageRequest(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	token string,
	model string,
) (*http.Request, error) {
	baseURL := account.GetOpenAIBaseURL()
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://api.openai.com"
	}
	validatedURL, err := s.validateUpstreamBaseURL(baseURL)
	if err != nil {
		return nil, err
	}
	targetURL := buildOpenAICompatibleGeminiImageURL(validatedURL, model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
	authHeaders, err := s.buildOpenAIAuthenticationHeaders(ctx, account, token)
	if err != nil {
		return nil, fmt.Errorf("build openai authentication headers: %w", err)
	}
	for key, values := range authHeaders {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	for key, values := range c.Request.Header {
		if !openaiPassthroughAllowedHeaders[strings.ToLower(key)] {
			continue
		}
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	req.Header.Set("Content-Type", "application/json")
	if customUA := account.GetOpenAIUserAgent(); customUA != "" {
		req.Header.Set("User-Agent", customUA)
	}
	account.ApplyHeaderOverrides(req.Header)
	SetActualOpenAIUpstreamEndpoint(c, openAICompatibleGeminiImageEndpoint(model))
	return req, nil
}

func (s *OpenAIGatewayService) buildOpenAIImagesRequest(
	ctx context.Context,
	c *gin.Context,
	account *Account,
	body []byte,
	contentType string,
	token string,
	endpoint string,
) (*http.Request, error) {
	targetURL := openAIImagesGenerationsURL
	if endpoint == openAIImagesEditsEndpoint {
		targetURL = openAIImagesEditsURL
	}
	baseURL := account.GetOpenAIBaseURL()
	if baseURL != "" {
		validatedURL, err := s.validateUpstreamBaseURL(baseURL)
		if err != nil {
			return nil, err
		}
		targetURL = buildOpenAIImagesURL(validatedURL, endpoint)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req = req.WithContext(WithHTTPUpstreamProfile(req.Context(), HTTPUpstreamProfileOpenAI))
	authHeaders, err := s.buildOpenAIAuthenticationHeaders(ctx, account, token)
	if err != nil {
		return nil, fmt.Errorf("build openai authentication headers: %w", err)
	}
	for key, values := range authHeaders {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	for key, values := range c.Request.Header {
		if !openaiPassthroughAllowedHeaders[strings.ToLower(key)] {
			continue
		}
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	if IsImageStudioManagedBilling(ctx) {
		if idempotencyKey := strings.TrimSpace(c.GetHeader("Idempotency-Key")); idempotencyKey != "" {
			req.Header.Set("Idempotency-Key", idempotencyKey)
		}
	}
	customUA := account.GetOpenAIUserAgent()
	if customUA != "" {
		req.Header.Set("User-Agent", customUA)
	}
	if strings.TrimSpace(contentType) != "" {
		req.Header.Set("Content-Type", contentType)
	}
	// 账号级请求头覆写（仅 openai api_key 账号启用时生效；OAuth 路径 no-op）
	account.ApplyHeaderOverrides(req.Header)
	return req, nil
}

func buildOpenAIImagesURL(base string, endpoint string) string {
	return buildOpenAIEndpointURL(base, endpoint)
}

func buildOpenAICompatibleGeminiImageBody(ctx context.Context, parsed *OpenAIImagesRequest) ([]byte, error) {
	if parsed == nil {
		return nil, fmt.Errorf("parsed images request is required")
	}
	parts := []map[string]any{{"text": strings.TrimSpace(parsed.Prompt)}}
	for _, upload := range parsed.Uploads {
		if len(upload.Data) == 0 {
			continue
		}
		contentType := strings.TrimSpace(upload.ContentType)
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		parts = append(parts, map[string]any{
			"inlineData": map[string]string{
				"mimeType": contentType,
				"data":     base64.StdEncoding.EncodeToString(upload.Data),
			},
		})
	}
	for _, rawURL := range parsed.InputImageURLs {
		rawURL = strings.TrimSpace(rawURL)
		if rawURL == "" {
			continue
		}
		data, contentType, err := DecodeImageStudioDataURL(rawURL)
		if err != nil {
			data, contentType, err = FetchImageStudioRemoteURL(ctx, rawURL)
		}
		if err != nil {
			return nil, err
		}
		parts = append(parts, map[string]any{
			"inlineData": map[string]string{
				"mimeType": contentType,
				"data":     base64.StdEncoding.EncodeToString(data),
			},
		})
	}
	payload := map[string]any{
		"contents": []map[string]any{{
			"parts": parts,
		}},
		"generationConfig": map[string]any{
			"responseModalities": []string{"TEXT", "IMAGE"},
		},
	}
	return json.Marshal(payload)
}

func convertGeminiNativeImageResponseToOpenAIImages(respBody []byte) ([]byte, int, error) {
	data := make([]map[string]any, 0)
	appendInline := func(inline gjson.Result) {
		if !inline.Exists() {
			return
		}
		b64 := strings.TrimSpace(inline.Get("data").String())
		if b64 == "" {
			return
		}
		item := map[string]any{"b64_json": b64}
		mimeType := strings.TrimSpace(inline.Get("mimeType").String())
		if mimeType == "" {
			mimeType = strings.TrimSpace(inline.Get("mime_type").String())
		}
		if mimeType != "" {
			item["mime_type"] = mimeType
		}
		data = append(data, item)
	}
	// Gemini REST usually returns inlineData while some SDKs and proxies return
	// inline_data. Resolve the alias per part: a part containing both aliases is
	// one image, but later parts are free to use the other spelling.
	gjson.GetBytes(respBody, "candidates").ForEach(func(_, candidate gjson.Result) bool {
		candidate.Get("content.parts").ForEach(func(_, part gjson.Result) bool {
			inline := part.Get("inlineData")
			if !inline.Exists() {
				inline = part.Get("inline_data")
			}
			appendInline(inline)
			return true
		})
		return true
	})
	if len(data) == 0 {
		return nil, 0, fmt.Errorf("gemini image response contained no image data")
	}
	out, err := json.Marshal(map[string]any{
		"created": time.Now().Unix(),
		"data":    data,
	})
	if err != nil {
		return nil, 0, err
	}
	return out, len(data), nil
}

func buildOpenAICompatibleGeminiImageURL(base string, model string) string {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	for _, suffix := range []string{
		"/v1/images/generations",
		"/v1/images/edits",
		"/images/generations",
		"/images/edits",
		"/v1",
	} {
		if strings.HasSuffix(base, suffix) {
			base = strings.TrimRight(strings.TrimSuffix(base, suffix), "/")
			break
		}
	}
	return base + openAICompatibleGeminiImageEndpoint(model)
}

func openAICompatibleGeminiImageEndpoint(model string) string {
	model = strings.TrimPrefix(strings.TrimSpace(model), "models/")
	return "/v1beta/models/" + model + ":generateContent"
}

func rewriteOpenAIImagesModel(body []byte, contentType string, model string) ([]byte, string, error) {
	model = strings.TrimSpace(model)
	if model == "" {
		return body, contentType, nil
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err == nil && strings.EqualFold(mediaType, "multipart/form-data") {
		rewrittenBody, rewrittenType, rewriteErr := rewriteOpenAIImagesMultipartModel(body, contentType, model)
		return rewrittenBody, rewrittenType, rewriteErr
	}
	rewritten, err := sjson.SetBytes(body, "model", model)
	if err != nil {
		return nil, "", fmt.Errorf("rewrite image request model: %w", err)
	}
	return rewritten, contentType, nil
}

func rewriteOpenAIImagesMultipartModel(body []byte, contentType string, model string) ([]byte, string, error) {
	_, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, "", fmt.Errorf("parse multipart content-type: %w", err)
	}
	boundary := strings.TrimSpace(params["boundary"])
	if boundary == "" {
		return nil, "", fmt.Errorf("multipart boundary is required")
	}

	reader := multipart.NewReader(bytes.NewReader(body), boundary)
	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)
	modelWritten := false

	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("read multipart body: %w", err)
		}

		formName := strings.TrimSpace(part.FormName())
		partHeader := cloneMultipartHeader(part.Header)
		target, err := writer.CreatePart(partHeader)
		if err != nil {
			_ = part.Close()
			return nil, "", fmt.Errorf("create multipart part: %w", err)
		}

		if formName == "model" && part.FileName() == "" {
			if _, err := target.Write([]byte(model)); err != nil {
				_ = part.Close()
				return nil, "", fmt.Errorf("rewrite multipart model: %w", err)
			}
			modelWritten = true
			_ = part.Close()
			continue
		}
		if _, err := io.Copy(target, part); err != nil {
			_ = part.Close()
			return nil, "", fmt.Errorf("copy multipart part: %w", err)
		}
		_ = part.Close()
	}

	if !modelWritten {
		if err := writer.WriteField("model", model); err != nil {
			return nil, "", fmt.Errorf("append multipart model field: %w", err)
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", fmt.Errorf("finalize multipart body: %w", err)
	}
	return buffer.Bytes(), writer.FormDataContentType(), nil
}

func cloneMultipartHeader(src textproto.MIMEHeader) textproto.MIMEHeader {
	dst := make(textproto.MIMEHeader, len(src))
	for key, values := range src {
		copied := make([]string, len(values))
		copy(copied, values)
		dst[key] = copied
	}
	return dst
}

func (s *OpenAIGatewayService) handleOpenAIImagesNonStreamingResponse(
	ctx context.Context,
	resp *http.Response,
	c *gin.Context,
	account *Account,
	parsed *OpenAIImagesRequest,
	publicModel string,
	upstreamModel string,
) (OpenAIUsage, int, []string, error) {
	body, err := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
	if err != nil {
		return OpenAIUsage{}, 0, nil, err
	}
	body, imageCount, imageOutputSizes, err := decorateOpenAIImagesResponseBody(
		body,
		parsed,
		publicModel,
		upstreamModel,
	)
	if err != nil {
		return OpenAIUsage{}, 0, nil, err
	}
	body = s.backfillOpenAIImagesB64JSON(ctx, account, parsed, body)
	usage, _ := extractOpenAIUsageFromJSONBytes(body)
	body, err = s.rewriteOpenAIImagesURLResponse(c, parsed, body)
	if err != nil {
		return usage, imageCount, imageOutputSizes, err
	}
	if rewrittenSizes := collectOpenAIResponseImageOutputSizesFromJSONBytes(body); len(rewrittenSizes) > 0 {
		imageOutputSizes = rewrittenSizes
	}
	responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	contentType := "application/json"
	if s.cfg != nil && !s.cfg.Security.ResponseHeaders.Enabled {
		if upstreamType := resp.Header.Get("Content-Type"); upstreamType != "" {
			contentType = upstreamType
		}
	}
	c.Data(resp.StatusCode, contentType, body)

	return usage, imageCount, imageOutputSizes, nil
}

func decorateOpenAIImagesResponseBody(
	body []byte,
	parsed *OpenAIImagesRequest,
	publicModel string,
	upstreamModel string,
) ([]byte, int, []string, error) {
	var response map[string]any
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, 0, nil, fmt.Errorf("parse images response: %w", err)
	}
	data, ok := response["data"].([]any)
	if !ok {
		return body, 0, nil, nil
	}
	sizes := make([]string, 0, len(data))
	for _, rawItem := range data {
		item, ok := rawItem.(map[string]any)
		if !ok {
			continue
		}
		if size := normalizeOpenAIImageResponseItem(item, response); size != "" {
			sizes = append(sizes, size)
		}
	}
	requestedN := len(data)
	requestedSize := ""
	if parsed != nil {
		requestedN = parsed.N
		requestedSize = parsed.Size
		if model := strings.TrimSpace(parsed.Model); model != "" {
			publicModel = model
		}
	}
	if requestedN <= 0 {
		requestedN = len(data)
	}
	response["requested_n"] = requestedN
	response["completed_n"] = len(data)
	response["failed_n"] = max(0, requestedN-len(data))
	response["requested_size"] = requestedSize
	response["model"] = strings.TrimSpace(publicModel)
	response["upstream_model"] = strings.TrimSpace(upstreamModel)
	if len(sizes) > 0 {
		response["size"] = sizes[0]
	}
	decorated, err := json.Marshal(response)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("encode images response: %w", err)
	}
	return decorated, len(data), sizes, nil
}

func (s *OpenAIGatewayService) handleOpenAIImagesStreamingResponse(
	resp *http.Response,
	c *gin.Context,
	startTime time.Time,
	parsed *OpenAIImagesRequest,
	direct bool,
) (OpenAIUsage, int, []string, *int, error) {
	responseheaders.WriteFilteredHeaders(c.Writer.Header(), resp.Header, s.responseHeaderFilter)
	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if contentType == "" {
		contentType = "text/event-stream"
	}
	c.Status(resp.StatusCode)
	c.Header("Content-Type", contentType)

	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		return OpenAIUsage{}, 0, nil, nil, fmt.Errorf("streaming is not supported by response writer")
	}

	usage := OpenAIUsage{}
	imageCounter := newOpenAIImageOutputCounter()
	var firstTokenMs *int
	clientDisconnected := false
	lastDownstreamWriteAt := time.Now()
	var fallbackBody bytes.Buffer
	fallbackBytes := int64(0)
	fallbackLimit := resolveUpstreamResponseReadLimit(s.cfg)
	seenSSEData := false
	fallbackTooLarge := false
	var sseData openAISSEDataAccumulator
	urlFormat := parsed != nil && strings.EqualFold(strings.TrimSpace(parsed.ResponseFormat), "url")
	var streamTransformErr error
	finish := func() error {
		if streamTransformErr != nil {
			return streamTransformErr
		}
		if direct && (!seenSSEData || imageCounter.Count() == 0) {
			return newOpenAIUpstreamStreamReadError(ErrOpenAIUpstreamStreamTruncated)
		}
		return nil
	}

	processSSEData := func(dataBytes []byte) {
		if streamTransformErr != nil {
			return
		}
		seenSSEData = true
		fallbackBody.Reset()
		fallbackBytes = 0
		if direct && string(dataBytes) != "[DONE]" && !gjson.ValidBytes(dataBytes) {
			streamTransformErr = newOpenAIUpstreamStreamReadError(fmt.Errorf("invalid image stream JSON"))
			return
		}
		mergeOpenAIUsage(&usage, dataBytes)
		if direct {
			if directUsage, ok := codexDirectImagesUsage(dataBytes); ok {
				mergeOpenAIUsageNonZero(&usage, directUsage)
			}
			if observer := upstreamResponseModelObserverFromContext(c); observer != nil {
				observer.Observe(gjson.GetBytes(dataBytes, "model").String(), strings.HasSuffix(gjson.GetBytes(dataBytes, "type").String(), ".completed"))
			}
			if upstreamErr := openAIImagesUpstreamErrorFromSSEPayload(dataBytes); upstreamErr != nil {
				streamTransformErr = upstreamErr
				if IsOpenAIImagesRetryableUpstreamError(upstreamErr) && imageCounter.Count() == 0 {
					return
				}
			}
		}
		payload := append([]byte(nil), dataBytes...)
		eventType := strings.TrimSpace(gjson.GetBytes(payload, "type").String())
		if direct && parsed != nil {
			if model := strings.TrimSpace(parsed.Model); model != "" {
				payload, _ = sjson.SetBytes(payload, "model", model)
			}
			if strings.HasPrefix(eventType, "image_generation.") && parsed.IsEdits() {
				eventType = strings.Replace(eventType, "image_generation.", "image_edit.", 1)
				payload, _ = sjson.SetBytes(payload, "type", eventType)
			}
		}
		if !urlFormat {
			imageCounter.AddSSEData(payload)
			if direct && string(dataBytes) != "[DONE]" {
				s.tryWriteOpenAIImagesStreamEvent(c, flusher, &clientDisconnected, &lastDownstreamWriteAt, eventType, payload)
			}
			return
		}
		if eventType == "" {
			if strings.TrimSpace(string(dataBytes)) == "[DONE]" {
				s.tryWriteOpenAIImagesStreamEvent(c, flusher, &clientDisconnected, &lastDownstreamWriteAt, "", dataBytes)
			}
			return
		}
		switch {
		case strings.HasSuffix(eventType, ".partial_image"):
			if b64 := openAIImagesSSEBase64(payload); b64 != "" {
				payload, _ = sjson.SetBytes(payload, "b64_json", b64)
			}
			payload, _ = sjson.DeleteBytes(payload, "url")
		case strings.HasSuffix(eventType, ".completed"):
			b64 := openAIImagesSSEBase64(payload)
			sourceURL := ""
			if b64 == "" {
				sourceURL = strings.TrimSpace(gjson.GetBytes(payload, "url").String())
			}
			if b64 == "" && sourceURL == "" {
				streamTransformErr = fmt.Errorf("completed image stream event did not contain image data")
				return
			}
			img := openAIResponsesImageResult{
				Result:        b64,
				SourceURL:     sourceURL,
				RevisedPrompt: strings.TrimSpace(gjson.GetBytes(payload, "revised_prompt").String()),
				OutputFormat:  strings.TrimSpace(gjson.GetBytes(payload, "output_format").String()),
				Size:          strings.TrimSpace(gjson.GetBytes(payload, "size").String()),
				Background:    strings.TrimSpace(gjson.GetBytes(payload, "background").String()),
				Quality:       strings.TrimSpace(gjson.GetBytes(payload, "quality").String()),
				Model:         strings.TrimSpace(gjson.GetBytes(payload, "model").String()),
			}
			results := []openAIResponsesImageResult{img}
			reconcileOpenAIResponsesImageResultSizes(results, nil)
			usageRaw := []byte(gjson.GetBytes(payload, "usage").Raw)
			stored, err := s.storeOpenAIImagesStreamResults(
				c,
				results,
				gjson.GetBytes(payload, "created_at").Int(),
				usageRaw,
				results[0],
			)
			if err != nil {
				streamTransformErr = err
				return
			}
			payload, _ = sjson.DeleteBytes(payload, "b64_json")
			payload, _ = sjson.DeleteBytes(payload, "url")
			payload = applyOpenAIImagesStreamStoredResult(payload, stored[0])
		}
		imageCounter.AddSSEData(payload)
		s.tryWriteOpenAIImagesStreamEvent(c, flusher, &clientDisconnected, &lastDownstreamWriteAt, eventType, payload)
	}

	flushSSEEvent := func() {
		sseData.Flush(processSSEData)
	}

	processLine := func(line []byte) {
		if len(line) == 0 {
			return
		}
		if firstTokenMs == nil {
			ms := int(time.Since(startTime).Milliseconds())
			firstTokenMs = &ms
		}
		if !urlFormat && !direct && !clientDisconnected {
			if _, writeErr := c.Writer.Write(line); writeErr != nil {
				clientDisconnected = true
				logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Images stream client disconnected, continue draining upstream for billing")
			} else {
				flusher.Flush()
				lastDownstreamWriteAt = time.Now()
			}
		}

		trimmedLine := strings.TrimRight(string(line), "\r\n")
		if _, ok := extractOpenAISSEDataLine(trimmedLine); ok || strings.TrimSpace(trimmedLine) == "" {
			sseData.AddLine(trimmedLine, processSSEData)
			return
		}
		if !seenSSEData && !fallbackTooLarge {
			fallbackBytes += int64(len(line))
			if fallbackBytes <= fallbackLimit {
				_, _ = fallbackBody.Write(line)
			} else {
				fallbackTooLarge = true
				fallbackBody.Reset()
			}
		}
	}

	finalizeFallbackBody := func() {
		if direct {
			return
		}
		if seenSSEData || fallbackBody.Len() == 0 {
			return
		}
		body := bytes.TrimSpace(fallbackBody.Bytes())
		if len(body) == 0 {
			return
		}
		mergeOpenAIUsage(&usage, body)
		imageCounter.AddJSONResponse(body)
	}

	streamInterval := s.openAIImageStreamDataInterval()
	keepaliveInterval := s.openAIImageStreamKeepaliveInterval()
	if streamInterval <= 0 && keepaliveInterval <= 0 {
		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadBytes('\n')
			processLine(line)
			if streamTransformErr != nil {
				_ = s.writeOpenAIImagesStreamEvent(c, flusher, "error", buildOpenAIImagesStreamErrorBody("failed to store generated image result"))
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, streamTransformErr
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				flushSSEEvent()
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, err
			}
		}
		flushSSEEvent()
		finalizeFallbackBody()
		return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, finish()
	}

	type readEvent struct {
		line []byte
		err  error
	}
	events := make(chan readEvent, 16)
	done := make(chan struct{})
	sendEvent := func(ev readEvent) bool {
		select {
		case events <- ev:
			return true
		case <-done:
			return false
		}
	}
	var lastReadAt int64
	atomic.StoreInt64(&lastReadAt, time.Now().UnixNano())
	go func() {
		defer close(events)
		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadBytes('\n')
			if len(line) > 0 {
				atomic.StoreInt64(&lastReadAt, time.Now().UnixNano())
			}
			if len(line) > 0 && !sendEvent(readEvent{line: line}) {
				return
			}
			if err == io.EOF {
				return
			}
			if err != nil {
				_ = sendEvent(readEvent{err: err})
				return
			}
		}
	}()
	defer close(done)

	var intervalTicker *time.Ticker
	if streamInterval > 0 {
		intervalTicker = time.NewTicker(streamInterval)
		defer intervalTicker.Stop()
	}
	var intervalCh <-chan time.Time
	if intervalTicker != nil {
		intervalCh = intervalTicker.C
	}

	var keepaliveTicker *time.Ticker
	if keepaliveInterval > 0 {
		keepaliveTicker = time.NewTicker(keepaliveInterval)
		defer keepaliveTicker.Stop()
	}
	var keepaliveCh <-chan time.Time
	if keepaliveTicker != nil {
		keepaliveCh = keepaliveTicker.C
	}

	for {
		select {
		case ev, ok := <-events:
			if !ok {
				flushSSEEvent()
				finalizeFallbackBody()
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, finish()
			}
			if ev.err != nil {
				flushSSEEvent()
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, ev.err
			}
			processLine(ev.line)
			if streamTransformErr != nil {
				_ = s.writeOpenAIImagesStreamEvent(c, flusher, "error", buildOpenAIImagesStreamErrorBody("failed to store generated image result"))
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, streamTransformErr
			}
		case <-intervalCh:
			lastRead := time.Unix(0, atomic.LoadInt64(&lastReadAt))
			if time.Since(lastRead) < streamInterval {
				continue
			}
			if clientDisconnected {
				return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, fmt.Errorf("image stream incomplete after timeout")
			}
			logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Images stream data interval timeout: interval=%s", streamInterval)
			_ = s.writeOpenAIImagesStreamEvent(c, flusher, "error", buildOpenAIImagesStreamErrorBody(fmt.Sprintf("upstream image stream idle for %s", streamInterval)))
			return usage, imageCounter.Count(), imageCounter.Sizes(), firstTokenMs, fmt.Errorf("image stream data interval timeout")
		case <-keepaliveCh:
			if clientDisconnected || time.Since(lastDownstreamWriteAt) < keepaliveInterval {
				continue
			}
			if _, writeErr := io.WriteString(c.Writer, ":\n\n"); writeErr != nil {
				clientDisconnected = true
				logger.LegacyPrintf("service.openai_gateway", "[OpenAI] Images stream client disconnected during keepalive, continue draining upstream for billing")
				continue
			}
			flusher.Flush()
			lastDownstreamWriteAt = time.Now()
		}
	}
}

func (s *OpenAIGatewayService) openAIImageStreamDataInterval() time.Duration {
	if s == nil || s.cfg == nil || s.cfg.Gateway.ImageStreamDataIntervalTimeout <= 0 {
		return 0
	}
	return time.Duration(s.cfg.Gateway.ImageStreamDataIntervalTimeout) * time.Second
}

func (s *OpenAIGatewayService) openAIImageStreamKeepaliveInterval() time.Duration {
	if s == nil || s.cfg == nil || s.cfg.Gateway.ImageStreamKeepaliveInterval <= 0 {
		return 0
	}
	return time.Duration(s.cfg.Gateway.ImageStreamKeepaliveInterval) * time.Second
}

func openAIImagesSSEBase64(payload []byte) string {
	if b64 := strings.TrimSpace(gjson.GetBytes(payload, "b64_json").String()); b64 != "" {
		return b64
	}
	rawURL := strings.TrimSpace(gjson.GetBytes(payload, "url").String())
	if !strings.HasPrefix(strings.ToLower(rawURL), "data:") {
		return ""
	}
	comma := strings.IndexByte(rawURL, ',')
	if comma < 0 || comma+1 >= len(rawURL) {
		return ""
	}
	return strings.TrimSpace(rawURL[comma+1:])
}

func extractOpenAIImagesBillableCountFromJSONBytes(body []byte) int {
	if count := extractOpenAIImageCountFromJSONBytes(body); count > 0 {
		return count
	}
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return 0
	}
	if count := int(gjson.GetBytes(body, "usage.images").Int()); count > 0 {
		return count
	}
	if count := int(gjson.GetBytes(body, "tool_usage.image_gen.images").Int()); count > 0 {
		return count
	}
	eventType := strings.TrimSpace(gjson.GetBytes(body, "type").String())
	if eventType == "" || !strings.HasSuffix(eventType, ".completed") {
		return 0
	}
	if gjson.GetBytes(body, "b64_json").Exists() || gjson.GetBytes(body, "url").Exists() {
		return 1
	}
	return 0
}

func mergeOpenAIUsage(dst *OpenAIUsage, body []byte) {
	if dst == nil {
		return
	}
	if parsed, ok := extractOpenAIUsageFromJSONBytes(body); ok {
		if parsed.InputTokens > 0 {
			dst.InputTokens = parsed.InputTokens
		}
		if parsed.OutputTokens > 0 {
			dst.OutputTokens = parsed.OutputTokens
		}
		if parsed.CacheReadInputTokens > 0 {
			dst.CacheReadInputTokens = parsed.CacheReadInputTokens
		}
		if parsed.ImageInputTokens > 0 {
			dst.ImageInputTokens = parsed.ImageInputTokens
		}
		if parsed.ImageOutputTokens > 0 {
			dst.ImageOutputTokens = parsed.ImageOutputTokens
		}
	}
}

func extractOpenAIImageCountFromJSONBytes(body []byte) int {
	return countOpenAIResponseImageOutputsFromJSONBytes(body)
}

type openAIImagePointerInfo struct {
	Pointer     string
	DownloadURL string
	B64JSON     string
	MimeType    string
	Prompt      string
}

func collectOpenAIImagePointers(body []byte) []openAIImagePointerInfo {
	if len(body) == 0 {
		return nil
	}
	prompt := ""
	for _, path := range []string{
		"message.metadata.dalle.prompt",
		"metadata.dalle.prompt",
		"revised_prompt",
	} {
		if value := strings.TrimSpace(gjson.GetBytes(body, path).String()); value != "" {
			prompt = value
			break
		}
	}
	matches := openAIImagePointerMatches(body)
	out := make([]openAIImagePointerInfo, 0, len(matches))
	for _, pointer := range matches {
		out = append(out, openAIImagePointerInfo{Pointer: pointer, Prompt: prompt})
	}
	return mergeOpenAIImagePointerInfos(out, collectOpenAIImageInlineAssets(body, prompt))
}

func openAIImagePointerMatches(body []byte) []string {
	raw := string(body)
	matches := make([]string, 0, 4)
	for _, prefix := range []string{"file-service://", "sediment://"} {
		start := 0
		for {
			idx := strings.Index(raw[start:], prefix)
			if idx < 0 {
				break
			}
			idx += start
			end := idx + len(prefix)
			for end < len(raw) {
				ch := raw[end]
				if ch != '-' && ch != '_' &&
					(ch < '0' || ch > '9') &&
					(ch < 'a' || ch > 'z') &&
					(ch < 'A' || ch > 'Z') {
					break
				}
				end++
			}
			matches = append(matches, raw[idx:end])
			start = end
		}
	}
	return dedupeStrings(matches)
}

func mergeOpenAIImagePointerInfos(existing []openAIImagePointerInfo, next []openAIImagePointerInfo) []openAIImagePointerInfo {
	if len(next) == 0 {
		return existing
	}
	seen := make(map[string]openAIImagePointerInfo, len(existing)+len(next))
	out := make([]openAIImagePointerInfo, 0, len(existing)+len(next))
	for _, item := range existing {
		if key := item.identityKey(); key != "" {
			seen[key] = item
		}
		out = append(out, item)
	}
	for _, item := range next {
		key := item.identityKey()
		if key == "" {
			continue
		}
		if existingItem, ok := seen[key]; ok {
			merged := mergeOpenAIImagePointerInfo(existingItem, item)
			if merged != existingItem {
				for i := range out {
					if out[i].identityKey() == key {
						out[i] = merged
						break
					}
				}
				seen[key] = merged
			}
			continue
		}
		seen[key] = item
		out = append(out, item)
	}
	return out
}

func (i openAIImagePointerInfo) identityKey() string {
	switch {
	case strings.TrimSpace(i.Pointer) != "":
		return "pointer:" + strings.TrimSpace(i.Pointer)
	case strings.TrimSpace(i.DownloadURL) != "":
		return "download:" + strings.TrimSpace(i.DownloadURL)
	case strings.TrimSpace(i.B64JSON) != "":
		b64 := strings.TrimSpace(i.B64JSON)
		if len(b64) > 64 {
			b64 = b64[:64]
		}
		return "b64:" + b64
	default:
		return ""
	}
}

func mergeOpenAIImagePointerInfo(existing, next openAIImagePointerInfo) openAIImagePointerInfo {
	merged := existing
	if strings.TrimSpace(merged.Pointer) == "" {
		merged.Pointer = next.Pointer
	}
	if strings.TrimSpace(merged.DownloadURL) == "" {
		merged.DownloadURL = next.DownloadURL
	}
	if strings.TrimSpace(merged.B64JSON) == "" {
		merged.B64JSON = next.B64JSON
	}
	if strings.TrimSpace(merged.MimeType) == "" {
		merged.MimeType = next.MimeType
	}
	if strings.TrimSpace(merged.Prompt) == "" {
		merged.Prompt = next.Prompt
	}
	return merged
}

func resolveOpenAIImageBytes(
	ctx context.Context,
	client *req.Client,
	headers http.Header,
	conversationID string,
	pointer openAIImagePointerInfo,
	errorBodyReadLimit int64,
) ([]byte, error) {
	if normalized := normalizeOpenAIImageBase64(pointer.B64JSON); normalized != "" {
		return base64.StdEncoding.DecodeString(normalized)
	}
	if downloadURL := strings.TrimSpace(pointer.DownloadURL); downloadURL != "" {
		return downloadOpenAIImageBytes(ctx, client, headers, downloadURL, errorBodyReadLimit)
	}
	if strings.TrimSpace(pointer.Pointer) == "" {
		return nil, fmt.Errorf("image asset is missing pointer, url, and base64 data")
	}
	downloadURL, err := fetchOpenAIImageDownloadURL(ctx, client, headers, conversationID, pointer.Pointer, errorBodyReadLimit)
	if err != nil {
		return nil, err
	}
	return downloadOpenAIImageBytes(ctx, client, headers, downloadURL, errorBodyReadLimit)
}

func normalizeOpenAIImageBase64(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(raw), "data:") {
		if idx := strings.Index(raw, ","); idx >= 0 && idx+1 < len(raw) {
			raw = raw[idx+1:]
		}
	}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimRight(raw, "=") + strings.Repeat("=", (4-len(raw)%4)%4)
	if raw == "" {
		return ""
	}
	if _, err := base64.StdEncoding.DecodeString(raw); err != nil {
		return ""
	}
	return raw
}

func collectOpenAIImageInlineAssets(body []byte, fallbackPrompt string) []openAIImagePointerInfo {
	if len(body) == 0 || !gjson.ValidBytes(body) {
		return nil
	}
	var decoded any
	if err := json.Unmarshal(body, &decoded); err != nil {
		return nil
	}
	var out []openAIImagePointerInfo
	walkOpenAIImageInlineAssets(decoded, strings.TrimSpace(fallbackPrompt), &out)
	return out
}

func walkOpenAIImageInlineAssets(node any, prompt string, out *[]openAIImagePointerInfo) {
	switch value := node.(type) {
	case map[string]any:
		localPrompt := prompt
		for _, key := range []string{"revised_prompt", "image_gen_title", "prompt"} {
			if v, ok := value[key].(string); ok && strings.TrimSpace(v) != "" {
				localPrompt = strings.TrimSpace(v)
				break
			}
		}
		item := openAIImagePointerInfo{
			Prompt:      localPrompt,
			Pointer:     firstNonEmptyString(value["asset_pointer"], value["pointer"]),
			DownloadURL: firstNonEmptyString(value["download_url"], value["url"], value["image_url"]),
			B64JSON:     firstNonEmptyString(value["b64_json"], value["base64"], value["image_base64"]),
			MimeType:    firstNonEmptyString(value["mime_type"], value["mimeType"], value["content_type"]),
		}
		switch {
		case strings.HasPrefix(strings.TrimSpace(item.Pointer), "file-service://"),
			strings.HasPrefix(strings.TrimSpace(item.Pointer), "sediment://"),
			isLikelyOpenAIImageDownloadURL(item.DownloadURL),
			normalizeOpenAIImageBase64(item.B64JSON) != "":
			*out = append(*out, item)
		}
		for _, child := range value {
			walkOpenAIImageInlineAssets(child, localPrompt, out)
		}
	case []any:
		for _, child := range value {
			walkOpenAIImageInlineAssets(child, prompt, out)
		}
	}
}

func firstNonEmptyString(values ...any) string {
	for _, value := range values {
		if s, ok := value.(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func isLikelyOpenAIImageDownloadURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	if strings.HasPrefix(strings.ToLower(raw), "data:image/") {
		return true
	}
	if !strings.HasPrefix(strings.ToLower(raw), "http://") && !strings.HasPrefix(strings.ToLower(raw), "https://") {
		return false
	}
	lower := strings.ToLower(raw)
	return strings.Contains(lower, "/download") ||
		strings.Contains(lower, ".png") ||
		strings.Contains(lower, ".jpg") ||
		strings.Contains(lower, ".jpeg") ||
		strings.Contains(lower, ".webp")
}

func fetchOpenAIImageDownloadURL(
	ctx context.Context,
	client *req.Client,
	headers http.Header,
	conversationID string,
	pointer string,
	errorBodyReadLimit int64,
) (string, error) {
	url := ""
	allowConversationRetry := false
	switch {
	case strings.HasPrefix(pointer, "file-service://"):
		fileID := strings.TrimPrefix(pointer, "file-service://")
		url = fmt.Sprintf("%s/%s/download", openAIChatGPTFilesURL, fileID)
	case strings.HasPrefix(pointer, "sediment://"):
		attachmentID := strings.TrimPrefix(pointer, "sediment://")
		url = fmt.Sprintf("https://chatgpt.com/backend-api/conversation/%s/attachment/%s/download", conversationID, attachmentID)
		allowConversationRetry = true
	default:
		return "", fmt.Errorf("unsupported image pointer: %s", pointer)
	}

	var lastErr error
	for attempt := 0; attempt < 8; attempt++ {
		var result struct {
			DownloadURL string `json:"download_url"`
		}
		resp, err := client.R().
			SetContext(ctx).
			SetHeaders(headerToMap(headers)).
			SetSuccessResult(&result).
			Get(url)
		if err != nil {
			lastErr = err
		} else if resp.IsSuccessState() && strings.TrimSpace(result.DownloadURL) != "" {
			return strings.TrimSpace(result.DownloadURL), nil
		} else {
			statusErr := newOpenAIImageStatusError(resp, "fetch image download url failed", errorBodyReadLimit)
			if !allowConversationRetry || !isOpenAIImageTransientConversationNotFoundError(statusErr) {
				return "", statusErr
			}
			lastErr = statusErr
		}
		if attempt == 7 {
			break
		}
		timer := time.NewTimer(750 * time.Millisecond)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return "", ctx.Err()
		case <-timer.C:
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("fetch image download url failed")
	}
	return "", lastErr
}

func downloadOpenAIImageBytes(ctx context.Context, client *req.Client, headers http.Header, downloadURL string, errorBodyReadLimit int64) ([]byte, error) {
	request := client.R().
		SetContext(ctx).
		DisableAutoReadResponse()

	if strings.HasPrefix(downloadURL, openAIChatGPTStartURL) {
		downloadHeaders := cloneHTTPHeader(headers)
		downloadHeaders.Set("Accept", "image/*,*/*;q=0.8")
		downloadHeaders.Del("Content-Type")
		request.SetHeaders(headerToMap(downloadHeaders))
	} else {
		userAgent := strings.TrimSpace(headers.Get("User-Agent"))
		if userAgent == "" {
			userAgent = openAIImageBackendUserAgent
		}
		request.SetHeader("User-Agent", userAgent)
	}

	resp, err := request.Get(downloadURL)
	if err != nil {
		return nil, err
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, newOpenAIImageStatusError(resp, "download image bytes failed", errorBodyReadLimit)
	}
	return io.ReadAll(io.LimitReader(resp.Body, openAIImageMaxDownloadBytes))
}

type openAIImageStatusError struct {
	StatusCode      int
	Message         string
	ResponseBody    []byte
	ResponseHeaders http.Header
	RequestID       string
	URL             string
}

func (e *openAIImageStatusError) Error() string {
	if e == nil {
		return "openai image backend request failed"
	}
	if e.Message != "" {
		return e.Message
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("openai image backend request failed: status %d", e.StatusCode)
	}
	return "openai image backend request failed"
}

func newOpenAIImageStatusError(resp *req.Response, fallback string, errorBodyReadLimit int64) error {
	if resp == nil {
		if strings.TrimSpace(fallback) == "" {
			fallback = "openai image backend request failed"
		}
		return fmt.Errorf("%s", fallback)
	}

	statusCode := resp.StatusCode
	headers := http.Header(nil)
	requestID := ""
	requestURL := ""
	body := []byte(nil)

	if resp.Response != nil {
		headers = resp.Header.Clone()
		requestID = strings.TrimSpace(resp.Header.Get("x-request-id"))
		if resp.Request != nil && resp.Request.URL != nil {
			requestURL = resp.Request.URL.String()
		}
		if resp.Body != nil {
			if errorBodyReadLimit <= 0 {
				errorBodyReadLimit = openAIUpstreamErrorBodyReadLimit
			}
			body, _ = io.ReadAll(io.LimitReader(resp.Body, errorBodyReadLimit))
			_ = resp.Body.Close()
		}
	}

	message := sanitizeUpstreamErrorMessage(extractUpstreamErrorMessage(body))
	if message == "" {
		prefix := strings.TrimSpace(fallback)
		if prefix == "" {
			prefix = "openai image backend request failed"
		}
		message = fmt.Sprintf("%s: status %d", prefix, statusCode)
	}

	return &openAIImageStatusError{
		StatusCode:      statusCode,
		Message:         message,
		ResponseBody:    body,
		ResponseHeaders: headers,
		RequestID:       requestID,
		URL:             requestURL,
	}
}

func isOpenAIImageTransientConversationNotFoundError(err error) bool {
	statusErr, ok := err.(*openAIImageStatusError)
	if !ok || statusErr == nil || statusErr.StatusCode != http.StatusNotFound {
		return false
	}
	msg := strings.ToLower(strings.TrimSpace(statusErr.Message))
	if strings.Contains(msg, "conversation_not_found") {
		return true
	}
	if strings.Contains(msg, "conversation") && strings.Contains(msg, "not found") {
		return true
	}
	bodyMsg := strings.ToLower(strings.TrimSpace(extractUpstreamErrorMessage(statusErr.ResponseBody)))
	if strings.Contains(bodyMsg, "conversation_not_found") {
		return true
	}
	return strings.Contains(bodyMsg, "conversation") && strings.Contains(bodyMsg, "not found")
}

func cloneHTTPHeader(src http.Header) http.Header {
	dst := make(http.Header, len(src))
	for key, values := range src {
		copied := make([]string, len(values))
		copy(copied, values)
		dst[key] = copied
	}
	return dst
}

func headerToMap(header http.Header) map[string]string {
	if len(header) == 0 {
		return nil
	}
	result := make(map[string]string, len(header))
	for key, values := range header {
		if len(values) == 0 {
			continue
		}
		result[key] = values[0]
	}
	return result
}

func dedupeStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}
