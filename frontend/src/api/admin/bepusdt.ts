/** Crypto exchange rate policy types used by the admin payment settings UI. */
export type CryptoRateSource = 'coingecko' | 'binance_c2c' | 'manual'
export type CryptoRateTradeType = 'BUY' | 'SELL' | ''

export interface CryptoRatePolicy {
  crypto: string
  fiat: string
  source: CryptoRateSource
  adjustment: string
  fixed_rate: string
  trade_type: CryptoRateTradeType
}

export interface CryptoRatePolicyView extends CryptoRatePolicy {
  base_rate: string
  effective_rate: string
  quoted_at?: string
  error?: string
}
