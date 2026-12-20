import { describe, expect, it } from 'vitest'
import {
  checkoutConfigurationProblem,
  paddleEnvironment,
  paddleTokenEnvironment,
} from '../lib/paddleCheckout'

describe('Paddle checkout environment checks', () => {
  it('reads production and sandbox from the client token prefix', () => {
    expect(paddleTokenEnvironment('live_example')).toBe('production')
    expect(paddleTokenEnvironment('test_example')).toBe('sandbox')
    expect(paddleTokenEnvironment('unknown_example')).toBe('unknown')
    expect(paddleEnvironment('live_example')).toBe('production')
    expect(paddleEnvironment('test_example')).toBe('sandbox')
  })

  it('accepts matching server and client environments', () => {
    expect(checkoutConfigurationProblem('production', 'live_example')).toBe('')
    expect(checkoutConfigurationProblem('sandbox', 'test_example')).toBe('')
  })

  it('rejects a stale bundle when the server environment does not match', () => {
    expect(checkoutConfigurationProblem('production', 'test_example')).toBe(
      'Checkout is out of date. Reload the page and try again.',
    )
    expect(checkoutConfigurationProblem('sandbox', 'live_example')).toBe(
      'Checkout is out of date. Reload the page and try again.',
    )
  })

  it('reports missing or unknown tokens instead of opening checkout', () => {
    expect(checkoutConfigurationProblem('production', '')).toBe(
      'Checkout is not configured for this build.',
    )
    expect(checkoutConfigurationProblem('production', 'unknown_token')).toBe(
      'Checkout is out of date. Reload the page and try again.',
    )
  })
})
