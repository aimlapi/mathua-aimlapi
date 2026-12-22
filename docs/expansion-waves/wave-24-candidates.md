# Wave 24 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| financial_math | 50 | `finmath` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `finmath.fi.compounding` | Discrete and continuous compounding conventions | `finmath.fixed_income` | `calc.deriv.exp_log`, `calc.seq.euler` |
| `finmath.fi.pv_cashflows` | Present value, annuities and net present value | `finmath.fixed_income` | `finmath.fi.compounding` |
| `finmath.fi.bond_pricing` | Fixed-rate bond pricing and accrued interest | `finmath.fixed_income` | `finmath.fi.pv_cashflows` |
| `finmath.fi.ytm` | Yield to maturity and internal rate of return | `finmath.fixed_income` | `finmath.fi.bond_pricing`, `numa.roots.newton` |
| `finmath.fi.duration` | Macaulay and modified duration | `finmath.fixed_income` | `finmath.fi.ytm`, `calc.deriv.concept` |
| `finmath.fi.convexity_immunization` | Bond convexity and portfolio immunization | `finmath.fixed_income` | `finmath.fi.duration` |
| `finmath.fi.spot_rates` | Zero-coupon yield curve and bootstrapping | `finmath.fixed_income` | `finmath.fi.bond_pricing` |
| `finmath.fi.forward_rates` | Implied forward rates and no-arbitrage curve | `finmath.fixed_income` | `finmath.fi.spot_rates` |
| `finmath.fi.interest_rate_swaps` | Interest rate swaps and par swap rates | `finmath.fixed_income` | `finmath.fi.forward_rates` |
| `finmath.fi.fra_futures` | Forward rate agreements and Eurodollar conventions | `finmath.fixed_income` | `finmath.fi.forward_rates` |
| `finmath.port.return_risk` | Expected return, variance and covariance of portfolios | `finmath.portfolio` | `stat.adv.variance`, `stat.adv.covariance`, `linalg.matrix.mult` |
| `finmath.port.mean_variance` | Markowitz mean-variance optimization | `finmath.portfolio` | `finmath.port.return_risk`, `optim.portfolio_socp` |
| `finmath.port.efficient_frontier` | Efficient frontier and two-fund separation | `finmath.portfolio` | `finmath.port.mean_variance` |
| `finmath.port.capm` | Capital asset pricing model and market beta | `finmath.portfolio` | `finmath.port.efficient_frontier` |
| `finmath.port.sharpe_sortino` | Sharpe ratio, Sortino ratio and information ratio | `finmath.portfolio` | `finmath.port.capm` |
| `finmath.port.apt_factors` | Arbitrage pricing theory and linear factor models | `finmath.portfolio` | `finmath.port.capm`, `linalg.matrix.rank` |
| `finmath.port.utility_risk_aversion` | Expected utility and Arrow-Pratt risk aversion | `finmath.portfolio` | `prob.expect.total`, `calc.deriv.applications` |
| `finmath.port.certainty_equivalent` | Certainty equivalents and portfolio choice | `finmath.portfolio` | `finmath.port.utility_risk_aversion`, `finmath.port.return_risk` |
| `finmath.port.kelly_criterion` | Log-optimal growth and the Kelly criterion | `finmath.portfolio` | `finmath.port.utility_risk_aversion`, `info.meas.kl_gibbs` |
| `finmath.port.risk_parity` | Diversification, marginal risk contribution and risk parity | `finmath.portfolio` | `finmath.port.return_risk` |
| `finmath.disc.forwards_futures` | Forwards, futures and cost-of-carry pricing | `finmath.discrete_derivatives` | `finmath.fi.compounding` |
| `finmath.disc.options_payoffs` | Call and put option payoffs and combinations | `finmath.discrete_derivatives` | `finmath.disc.forwards_futures` |
| `finmath.disc.put_call_parity` | Put-call parity and no-arbitrage bounds | `finmath.discrete_derivatives` | `finmath.disc.options_payoffs` |
| `finmath.disc.one_step_binomial` | One-step binomial replication and no-arbitrage | `finmath.discrete_derivatives` | `finmath.disc.options_payoffs`, `linalg.systems.matrix` |
| `finmath.disc.risk_neutral` | Risk-neutral probability and martingale pricing | `finmath.discrete_derivatives` | `finmath.disc.one_step_binomial`, `prob.process.martingale` |
| `finmath.disc.multi_step_binomial` | Multi-step binomial trees and backward induction | `finmath.discrete_derivatives` | `finmath.disc.risk_neutral` |
| `finmath.disc.ftap_first` | First Fundamental Theorem of Asset Pricing | `finmath.discrete_derivatives` | `finmath.disc.risk_neutral`, `optim.strong_duality` |
| `finmath.disc.ftap_second` | Market completeness and Second Fundamental Theorem | `finmath.discrete_derivatives` | `finmath.disc.ftap_first` |
| `finmath.disc.american_options` | American options and optimal stopping on trees | `finmath.discrete_derivatives` | `finmath.disc.multi_step_binomial`, `prob.martingale.stopping` |
| `finmath.disc.discrete_dividends` | Discrete dividends and early-exercise boundaries | `finmath.discrete_derivatives` | `finmath.disc.american_options` |
| `finmath.bs.gbm` | Geometric Brownian motion and lognormal returns | `finmath.black_scholes` | `prob.process.brownian`, `prob.stoch.ito_formula` |
| `finmath.bs.pde_derivation` | Black-Scholes-Merton PDE via delta hedging | `finmath.black_scholes` | `finmath.bs.gbm`, `ode.pde.heat` |
| `finmath.bs.closed_form` | Black-Scholes closed-form pricing formula | `finmath.black_scholes` | `finmath.bs.pde_derivation`, `finmath.disc.put_call_parity` |
| `finmath.bs.girsanov_numeraire` | Girsanov theorem and change of numeraire | `finmath.black_scholes` | `finmath.bs.gbm`, `prob.stoch.girsanov` |
| `finmath.bs.delta_gamma` | Option Greeks: Delta and Gamma | `finmath.black_scholes` | `finmath.bs.closed_form` |
| `finmath.bs.vega_theta_rho` | Option Greeks: Vega, Theta and Rho | `finmath.black_scholes` | `finmath.bs.delta_gamma` |
| `finmath.bs.delta_gamma_hedging` | Dynamic delta and delta-gamma hedging | `finmath.black_scholes` | `finmath.bs.vega_theta_rho` |
| `finmath.bs.implied_volatility` | Implied volatility and the volatility smile | `finmath.black_scholes` | `finmath.bs.closed_form`, `numa.roots.newton` |
| `finmath.bs.feynman_kac` | Feynman-Kac link between PDEs and expectations | `finmath.black_scholes` | `finmath.bs.pde_derivation`, `finmath.bs.girsanov_numeraire` |
| `finmath.bs.merton_dividends` | Continuous dividends and Garman-Kohlhagen FX options | `finmath.black_scholes` | `finmath.bs.closed_form` |
| `finmath.rr.vasicek_cir` | Short-rate models: Vasicek and Cox-Ingersoll-Ross | `finmath.rates_risk` | `finmath.fi.spot_rates`, `prob.process.sde` |
| `finmath.rr.hull_white` | No-arbitrage calibration and Hull-White model | `finmath.rates_risk` | `finmath.rr.vasicek_cir` |
| `finmath.rr.hjm_framework` | Heath-Jarrow-Morton forward-rate drift condition | `finmath.rates_risk` | `finmath.rr.hull_white`, `finmath.fi.forward_rates` |
| `finmath.rr.exotics_barrier` | Barrier and lookback path-dependent options | `finmath.rates_risk` | `finmath.bs.closed_form` |
| `finmath.rr.asian_options` | Asian arithmetic and geometric average options | `finmath.rates_risk` | `finmath.bs.closed_form` |
| `finmath.rr.local_vol_dupire` | Local volatility and Dupire's equation | `finmath.rates_risk` | `finmath.bs.implied_volatility` |
| `finmath.rr.stochastic_vol_heston` | Stochastic volatility and the Heston model | `finmath.rates_risk` | `finmath.rr.local_vol_dupire`, `finmath.rr.vasicek_cir` |
| `finmath.rr.credit_merton` | Structural credit risk and Merton's default model | `finmath.rates_risk` | `finmath.bs.closed_form` |
| `finmath.rr.credit_intensity` | Reduced-form intensity models and credit default swaps | `finmath.rates_risk` | `finmath.rr.credit_merton`, `prob.dist.poisson_process` |
| `finmath.rr.monte_carlo_pricing` | Monte Carlo option pricing and variance reduction | `finmath.rates_risk` | `finmath.bs.feynman_kac`, `numa.stochastic.antithetic` |
