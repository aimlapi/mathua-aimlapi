# Wave 27 candidate ledger

Status: implemented on 2026-12-21.

| Domain | Concepts | Course |
|---|---:|---|
| signal_control | 50 | `sigctrl` |

## Candidate concepts

| id | Label | Subdomain | Prerequisite |
|---|---|---|---|
| `sigctrl.lti.signals_energy` | Continuous and discrete signals, energy and power | `sigctrl.lti` | `calc.integral.definite`, `complex.ops.modulus` |
| `sigctrl.lti.impulse_step` | Unit impulse, unit step and sifting property | `sigctrl.lti` | `sigctrl.lti.signals_energy` |
| `sigctrl.lti.system_properties` | Linearity, time invariance and memory | `sigctrl.lti` | `sigctrl.lti.impulse_step` |
| `sigctrl.lti.discrete_convolution` | Discrete-time convolution sums | `sigctrl.lti` | `sigctrl.lti.system_properties` |
| `sigctrl.lti.continuous_convolution` | Continuous-time convolution integrals | `sigctrl.lti` | `sigctrl.lti.discrete_convolution`, `ode.transforms.convolution` |
| `sigctrl.lti.causality` | Causality and impulse-response support | `sigctrl.lti` | `sigctrl.lti.discrete_convolution` |
| `sigctrl.lti.bibo_stability` | BIBO stability and absolute summability | `sigctrl.lti` | `sigctrl.lti.causality`, `calc.series.positive_terms` |
| `sigctrl.lti.diff_equations` | Linear constant-coefficient difference equations | `sigctrl.lti` | `sigctrl.lti.discrete_convolution`, `discrete.sequences.linear_recurrence` |
| `sigctrl.lti.eigenfunctions` | Complex exponentials as LTI eigenfunctions | `sigctrl.lti` | `sigctrl.lti.continuous_convolution`, `complex.adv.exponential` |
| `sigctrl.lti.block_interconnect` | Series, parallel and feedback LTI interconnections | `sigctrl.lti` | `sigctrl.lti.system_properties` |
| `sigctrl.tr.ctft` | Continuous-time Fourier transform and duality | `sigctrl.transforms` | `sigctrl.lti.eigenfunctions`, `ode.transforms.fourier` |
| `sigctrl.tr.dtft` | Discrete-time Fourier transform and spectral periodicity | `sigctrl.transforms` | `sigctrl.tr.ctft` |
| `sigctrl.tr.dft` | Discrete Fourier transform and circular convolution | `sigctrl.transforms` | `sigctrl.tr.dtft`, `linalg.matrix.mult` |
| `sigctrl.tr.fft` | Cooley-Tukey fast Fourier transform complexity | `sigctrl.transforms` | `sigctrl.tr.dft` |
| `sigctrl.tr.parseval_energy` | Parseval and Plancherel energy conservation | `sigctrl.transforms` | `sigctrl.tr.dft`, `linalg.inner_product` |
| `sigctrl.tr.laplace_roc` | Bilateral Laplace transform and regions of convergence | `sigctrl.transforms` | `sigctrl.lti.bibo_stability`, `ode.transforms.laplace` |
| `sigctrl.tr.z_transform` | Z-transform and discrete regions of convergence | `sigctrl.transforms` | `sigctrl.tr.dtft`, `sigctrl.lti.diff_equations` |
| `sigctrl.tr.inverse_z` | Inverse Z-transform via partial fractions and residues | `sigctrl.transforms` | `sigctrl.tr.z_transform`, `complex.adv.residue` |
| `sigctrl.tr.poles_zeros` | Poles, zeros and geometric frequency response | `sigctrl.transforms` | `sigctrl.tr.laplace_roc`, `sigctrl.tr.z_transform` |
| `sigctrl.tr.allpass_minphase` | Minimum-phase and all-pass systems | `sigctrl.transforms` | `sigctrl.tr.poles_zeros` |
| `sigctrl.sf.nyquist_shannon` | Nyquist-Shannon sampling theorem | `sigctrl.sampling_filters` | `sigctrl.tr.ctft`, `sigctrl.tr.dtft` |
| `sigctrl.sf.aliasing` | Spectral aliasing and anti-aliasing filters | `sigctrl.sampling_filters` | `sigctrl.sf.nyquist_shannon` |
| `sigctrl.sf.windowing_leakage` | Finite windowing and spectral leakage | `sigctrl.sampling_filters` | `sigctrl.tr.dft` |
| `sigctrl.sf.fir_design` | Linear-phase FIR digital filters | `sigctrl.sampling_filters` | `sigctrl.sf.windowing_leakage`, `sigctrl.tr.z_transform` |
| `sigctrl.sf.iir_design` | IIR filters: Butterworth, Chebyshev and bilinear transform | `sigctrl.sampling_filters` | `sigctrl.tr.poles_zeros` |
| `sigctrl.sf.psd_wiener_khinchin` | Autocorrelation and Wiener-Khinchin power spectral density | `sigctrl.sampling_filters` | `sigctrl.tr.ctft`, `prob.process.stationary` |
| `sigctrl.sf.wiener_filter` | Optimal Wiener filtering for noisy signals | `sigctrl.sampling_filters` | `sigctrl.sf.psd_wiener_khinchin` |
| `sigctrl.sf.stft_spectrogram` | Short-time Fourier transform and time-frequency resolution | `sigctrl.sampling_filters` | `sigctrl.sf.windowing_leakage` |
| `sigctrl.sf.wavelets` | Haar and multiresolution wavelet filter banks | `sigctrl.sampling_filters` | `sigctrl.sf.stft_spectrogram` |
| `sigctrl.sf.multirate` | Decimation, interpolation and polyphase resampling | `sigctrl.sampling_filters` | `sigctrl.sf.aliasing`, `sigctrl.sf.fir_design` |
| `sigctrl.cc.feedback_sensitivity` | Closed-loop feedback, sensitivity and disturbance rejection | `sigctrl.classical_control` | `sigctrl.lti.block_interconnect`, `sigctrl.tr.laplace_roc` |
| `sigctrl.cc.steady_state_error` | System type and steady-state tracking errors | `sigctrl.classical_control` | `sigctrl.cc.feedback_sensitivity` |
| `sigctrl.cc.routh_hurwitz` | Routh-Hurwitz algebraic stability criterion | `sigctrl.classical_control` | `sigctrl.cc.feedback_sensitivity` |
| `sigctrl.cc.root_locus` | Evans root-locus rules and asymptotes | `sigctrl.classical_control` | `sigctrl.cc.routh_hurwitz`, `sigctrl.tr.poles_zeros` |
| `sigctrl.cc.bode_plots` | Bode magnitude and phase asymptotes | `sigctrl.classical_control` | `sigctrl.tr.poles_zeros` |
| `sigctrl.cc.nyquist_stability` | Argument principle and Nyquist stability criterion | `sigctrl.classical_control` | `sigctrl.cc.bode_plots`, `complex.adv.residue` |
| `sigctrl.cc.gain_phase_margins` | Gain margin, phase margin and robustness | `sigctrl.classical_control` | `sigctrl.cc.nyquist_stability` |
| `sigctrl.cc.lead_lag` | Lead and lag frequency-domain compensators | `sigctrl.classical_control` | `sigctrl.cc.gain_phase_margins` |
| `sigctrl.cc.pid_control` | PID control architecture and tuning tradeoffs | `sigctrl.classical_control` | `sigctrl.cc.steady_state_error`, `sigctrl.cc.gain_phase_margins` |
| `sigctrl.cc.delay_nonmin` | Time delays and right-half-plane zero limitations | `sigctrl.classical_control` | `sigctrl.cc.gain_phase_margins`, `sigctrl.tr.allpass_minphase` |
| `sigctrl.ss.realizations` | State-space models and matrix exponential response | `sigctrl.state_space` | `sigctrl.tr.laplace_roc`, `ode.systems.matrix_exp` |
| `sigctrl.ss.similarity_canonical` | Similarity transforms and controllable canonical forms | `sigctrl.state_space` | `sigctrl.ss.realizations`, `linalg.matrix.rank` |
| `sigctrl.ss.controllability` | Kalman controllability rank test and Gramian | `sigctrl.state_space` | `sigctrl.ss.realizations` |
| `sigctrl.ss.observability` | Observability rank test and duality | `sigctrl.state_space` | `sigctrl.ss.controllability` |
| `sigctrl.ss.kalman_decomp` | Minimal realizations and Kalman decomposition | `sigctrl.state_space` | `sigctrl.ss.observability` |
| `sigctrl.ss.pole_placement` | State feedback and Ackermann pole placement | `sigctrl.state_space` | `sigctrl.ss.controllability` |
| `sigctrl.ss.luenberger_observer` | Luenberger state observers and estimation error | `sigctrl.state_space` | `sigctrl.ss.observability` |
| `sigctrl.ss.separation_principle` | Output feedback and the separation principle | `sigctrl.state_space` | `sigctrl.ss.pole_placement`, `sigctrl.ss.luenberger_observer` |
| `sigctrl.ss.lyapunov_control` | Lyapunov matrix equations for linear control stability | `sigctrl.state_space` | `sigctrl.ss.realizations`, `ode.nonlinear.lyapunov` |
| `sigctrl.ss.kalman_hinf` | Kalman-Bucy filtering, LQG and H-infinity robustness | `sigctrl.state_space` | `sigctrl.ss.separation_principle`, `optim.lqr`, `prob.process.kalman` |
