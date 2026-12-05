package service

import (
	"errors"
	"io"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// errAnthropicNativeClientGone interrupts a wait without stopping the line pump,
// so the compatibility reader can continue draining upstream usage.
var errAnthropicNativeClientGone = errors.New("client gone")

// nextOrClientGone 与 next 相同，另在等待期间 clientGone 关闭时返回
// errAnthropicNativeClientGone。clientGone 为 nil 时不监听。
func (p *anthropicNativeLinePump) nextOrClientGone(clientGone <-chan struct{}) (string, error) {
	var timeoutCh <-chan time.Time
	if p.timer != nil {
		timeoutCh = p.timer.C
	}
	select {
	case ev, ok := <-p.events:
		return p.deliver(ev, ok)
	case <-timeoutCh:
		select {
		case ev, ok := <-p.events:
			return p.deliver(ev, ok)
		default:
			return "", errAnthropicNativeStreamIdle
		}
	case <-clientGone:
		return "", errAnthropicNativeClientGone
	}
}

// deliver 交付一次读取结果；ok=false 表示泵 goroutine 已结束。
func (p *anthropicNativeLinePump) deliver(ev anthropicNativeLineEvent, ok bool) (string, error) {
	if !ok {
		return "", io.EOF
	}
	p.resetTimer()
	return ev.line, ev.err
}

// enableInterval 在读间隔上限未启用时以 interval 启用，计时从调用时起算；
// 已启用时不变。只能在调用 next 的 goroutine 中调用。
func (p *anthropicNativeLinePump) enableInterval(interval time.Duration) {
	if p.timer != nil || interval <= 0 {
		return
	}
	p.interval = interval
	p.timer = time.NewTimer(interval)
}

// anthropicNativeStreamInterval 返回 Anthropic 上游协议转换路径适用的读间隔上限；
// gateway.stream_data_interval_timeout <= 0 时视为禁用。
func anthropicNativeStreamInterval(cfg *config.Config) time.Duration {
	if cfg != nil && cfg.Gateway.StreamDataIntervalTimeout > 0 {
		return time.Duration(cfg.Gateway.StreamDataIntervalTimeout) * time.Second
	}
	return 0
}
