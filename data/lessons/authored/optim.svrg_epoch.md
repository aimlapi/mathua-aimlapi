# Snapshots and epochs

SVRG organises its work in epochs. One epoch is one pass over the data, and its boundaries decide when the snapshot is refreshed.

This lesson develops Snapshots and epochs in optimization. It brings together Epoch length, The snapshot point and Cost per epoch and connects the key steps through worked examples and checks. Use the definitions and conditions in each section before working the practice problems.

## Epoch length

The inner loop runs for a fixed number of steps, often equal to the sample count. A shorter epoch refreshes more often and lowers bias, while a longer epoch amortises the full gradient over more cheap steps.

## The snapshot point

The snapshot is taken at the iterate where the epoch begins. If the iterate moves far during the epoch the correction weakens, which is why the step size is kept small relative to the strong convexity.

## Cost per epoch

Each epoch costs one full gradient plus one sample gradient per inner step. The full pass is a small fraction of the epoch when the sample count is large, so the method stays close to the sample cost.

To check your understanding, fix the inner steps, take it at the epoch start and pay one full gradient.

Treating the snapshot as an epoch boundary makes the memory and the cost accounting explicit, which is how SVRG is implemented and how its learning rate is tuned.

## Worked example

Plan one SVRG epoch over ten thousand samples with an inner loop of a thousand steps.

**Step 1. Snapshot.** One full pass computes the snapshot gradient, costing ten thousand sample gradients.

**Step 2. Inner loop.** A thousand steps cost a thousand sample gradients, each with a snapshot correction.

**Step 3. Ratio.** The epoch costs eleven thousand gradient evaluations for a thousand progress steps.

**Answer.** The snapshot dominates the cost when the inner loop is short, so the loop length is chosen to amortise it.

**Check.** An inner loop of ten thousand steps would make the snapshot a tenth of the cost, at the price of a staler reference point.

## Theorem

SVRG needs an inner-loop length proportional to the condition number to reach its linear rate, and the snapshot pass is amortised over that loop. The optimal length balances the snapshot cost against the staleness of the correction.

### Common mistake

Refreshing after every few steps. The snapshot then costs as much as the progress it enables, and the method degenerates to plain stochastic descent.

## Definition

One epoch is one pass over the data, and its boundaries decide when the snapshot is refreshed.

## Notation

A decision variable is written \(x\), an objective \(f(x)\) and a constraint \(g(x) \le 0\). The gradient is written \(\nabla f(x)\).

## Related concepts

This lesson builds on Stochastic variance-reduced gradients and applies them to Snapshots and epochs.
