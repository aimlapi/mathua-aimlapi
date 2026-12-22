# Exact sequences of maps

An exact sequence links a chain of vector spaces by linear maps so that the image of each map equals the kernel of the next. That single matching condition packages injectivity, surjectivity, isomorphisms, kernels, images and quotient spaces into one diagram. In finite dimensions it turns diagram structure directly into dimension counts, and for short exact sequences it guarantees a direct-sum splitting.

## Definition

Let $\mathbb{F}$ be a field (such as $\mathbb{R}$ or $\mathbb{C}$). Recall that for a linear map $T : V \to W$ between vector spaces over $\mathbb{F}$, its **kernel** is $\ker T = \{v \in V : T(v) = 0\}$ and its **image** is $\mathrm{im}\,T = \{T(v) : v \in V\}$.

A **sequence of linear maps** over $\mathbb{F}$ is a chain of vector spaces over $\mathbb{F}$ and linear maps between consecutive spaces,

$$\cdots \to V_{k+1} \xrightarrow{T_{k+1}} V_k \xrightarrow{T_k} V_{k-1} \to \cdots$$

indexed by consecutive integers. A finite chain $V_n \xrightarrow{T_n} V_{n-1} \to \cdots \xrightarrow{T_1} V_0$ requires $n \ge 1$ for at least one map and $n \ge 2$ for an interior space.

At an **interior space** $V_k$ (a space with both an incoming map $T_{k+1} : V_{k+1} \to V_k$ and an outgoing map $T_k : V_k \to V_{k-1}$), the sequence is **exact at $V_k$** if

$$\mathrm{im}\,T_{k+1} = \ker T_k.$$

The sequence is **exact** if it is exact at every interior space. Edge condition: exactness is defined only at spaces that have both an incoming and an outgoing map; an unguarded endpoint of a finite chain carries no exactness condition.

Write 0 (short for $\{0\}$) for the 0-dimensional vector space over $\mathbb{F}$. For every vector space $U$ over $\mathbb{F}$, there is a unique linear map $0 \to U$ (with image $\{0\}$) and a unique linear map $U \to 0$ (with kernel $U$).

A **short exact sequence** over $\mathbb{F}$ is a five-term exact sequence bounded by zero spaces at both ends:

$$0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$$

where $U$, $V$ and $W$ are vector spaces over $\mathbb{F}$ and $i : U \to V$ and $\pi : V \to W$ are linear maps. It has three spaces $U$, $V$ and $W$ (any of which may be $\{0\}$) connected by two linear maps $i$ and $\pi$, flanked by the two unique zero maps $0 \to U$ and $W \to 0$.

Two canonical constructions supply most examples:

- Every subspace $U \subseteq V$ determines the short exact sequence $0 \to U \xrightarrow{\iota} V \xrightarrow{\pi} V/U \to 0$, where $\iota(u) = u$ is the inclusion and $\pi(v) = v + U$ is the quotient projection from Quotient spaces.
- Every linear map $T : V \to W$ determines the short exact sequence $0 \to \ker T \xrightarrow{\iota} V \xrightarrow{T} \mathrm{im}\,T \to 0$.

## Exactness

Exactness at an interior space $V_k$ is an equality of two subspaces of $V_k$, so proving $\mathrm{im}\,T_{k+1} = \ker T_k$ requires verifying two inclusions:

1. **$\mathrm{im}\,T_{k+1} \subseteq \ker T_k$**, which is equivalent to the composition identity $T_k \circ T_{k+1} = 0$ (every output of $T_{k+1}$ is sent to the zero vector by $T_k$).
2. **$\ker T_k \subseteq \mathrm{im}\,T_{k+1}$**, meaning every vector $v \in V_k$ with $T_k(v) = 0$ can be written as $v = T_{k+1}(u)$ for some $u \in V_{k+1}$.

When a zero space flanks a map, exactness at the adjacent interior space translates directly into a standard mapping property:

- **Left zero ($0 \to U \xrightarrow{i} V$):** the incoming map $0 \to U$ has image $\{0\}$, so exactness at $U$ says $\ker i = \{0\}$, which holds if and only if $i$ is **injective**.
- **Right zero ($V \xrightarrow{\pi} W \to 0$):** the outgoing map $W \to 0$ has kernel $W$, so exactness at $W$ says $\mathrm{im}\,\pi = W$, which holds if and only if $\pi$ is **surjective**.
- **Zeros on both sides ($0 \to U \xrightarrow{T} W \to 0$):** $T$ is both injective and surjective, hence an **isomorphism**.
- **Short exact sequence ($0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$):** exactness at $U$, $V$ and $W$ means simultaneously that $i$ is injective, $\mathrm{im}\,i = \ker\pi$ and $\pi$ is surjective. By the first isomorphism theorem from Quotient spaces, $V/\mathrm{im}\,i = V/\ker\pi \cong W$, while $U \cong \mathrm{im}\,i$. In the edge cases $U = \{0\}$ or $W = \{0\}$, exactness forces $\pi$ or $i$ respectively to be an isomorphism; if $V = \{0\}$, then both $U = \{0\}$ and $W = \{0\}$.

When $U$, $V$ and $W$ are finite-dimensional, exactness forces the alternating sum of dimensions $\dim U - \dim V + \dim W$ to vanish (proved in the next section).

### Worked example: verifying a short exact sequence

Consider the real vector spaces $U = \mathbb{R}^2$, $V = \mathbb{R}^3$ and $W = \mathbb{R}$ with linear maps

$$i : \mathbb{R}^2 \to \mathbb{R}^3,\quad i(x, y) = (x, y, x + y), \qquad \pi : \mathbb{R}^3 \to \mathbb{R},\quad \pi(a, b, c) = a + b - c.$$

Test whether $0 \to \mathbb{R}^2 \xrightarrow{i} \mathbb{R}^3 \xrightarrow{\pi} \mathbb{R} \to 0$ is exact.

**Step 1 (exactness at $\mathbb{R}^2$).** Suppose $i(x, y) = (0, 0, 0)$. Then $(x, y, x + y) = (0, 0, 0)$, which forces $x = 0$ and $y = 0$. Hence $\ker i = \{(0, 0)\} = \mathrm{im}(0 \to \mathbb{R}^2)$, so $i$ is injective.

**Step 2 (exactness at $\mathbb{R}^3$).** First check $\mathrm{im}\,i \subseteq \ker\pi$: for every $(x, y) \in \mathbb{R}^2$,

$$\pi(i(x, y)) = \pi(x, y, x + y) = x + y - (x + y) = 0,$$

so $\mathrm{im}\,i \subseteq \ker\pi$. Next check $\ker\pi \subseteq \mathrm{im}\,i$: if $(a, b, c) \in \ker\pi$, then $a + b - c = 0$, so $c = a + b$ and therefore $(a, b, c) = (a, b, a + b) = i(a, b) \in \mathrm{im}\,i$. Combining both inclusions gives $\mathrm{im}\,i = \ker\pi$.

**Step 3 (exactness at $\mathbb{R}$).** Given any scalar $w \in \mathbb{R}$, the vector $(0, 0, -w) \in \mathbb{R}^3$ satisfies $\pi(0, 0, -w) = 0 + 0 - (-w) = w$. Thus $\mathrm{im}\,\pi = \mathbb{R} = \ker(\mathbb{R} \to 0)$, so $\pi$ is surjective.

**Conclusion and check.** All three interior nodes are exact, so $0 \to \mathbb{R}^2 \xrightarrow{i} \mathbb{R}^3 \xrightarrow{\pi} \mathbb{R} \to 0$ is a short exact sequence. As a dimension check, the alternating sum is

$$2 - 3 + 1 = 0$$

## Dimension

Over finite-dimensional vector spaces, exactness imposes an exact linear equation on dimensions. Both hypotheses are essential: every space in the sequence must be **finite-dimensional**, and the sequence must be bounded by **zero spaces at both ends**.

For a short exact sequence $0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$ of finite-dimensional vector spaces over $\mathbb{F}$,

$$\dim V = \dim U + \dim W,$$

or equivalently $\dim U - \dim V + \dim W = 0$. Knowing any two of the three dimensions determines the third: $\dim V = \dim U + \dim W$, $\dim U = \dim V - \dim W$ and $\dim W = \dim V - \dim U$.

More generally, let $n \ge 0$ be an integer and let

$$0 \to V_n \xrightarrow{T_n} V_{n-1} \xrightarrow{T_{n-1}} \cdots \xrightarrow{T_2} V_1 \xrightarrow{T_1} V_0 \to 0$$

be a finite bounded exact sequence of finite-dimensional vector spaces over $\mathbb{F}$. Define the **Euler characteristic** of this sequence to be the alternating sum of dimensions $\chi = \sum_{k=0}^{n} (-1)^k \dim V_k$. By applying rank-nullity $\dim V_k = \dim\ker T_k + \dim\mathrm{im}\,T_k$ at every node and replacing $\dim\ker T_k$ with $\dim\mathrm{im}\,T_{k+1}$, consecutive ranks cancel in pairs and yield

$$\sum_{k=0}^{n} (-1)^k \dim V_k = 0.$$

Special cases recover familiar facts:

- $n = 0$ ($0 \to V_0 \to 0$): $\dim V_0 = 0$, so $V_0 = \{0\}$.
- $n = 1$ ($0 \to V_1 \xrightarrow{T_1} V_0 \to 0$): $\dim V_0 - \dim V_1 = 0$, so isomorphic finite-dimensional spaces have equal dimension.
- $n = 2$ ($0 \to V_2 \to V_1 \to V_0 \to 0$): $\dim V_0 - \dim V_1 + \dim V_2 = 0$, giving $\dim V_1 = \dim V_2 + \dim V_0$.

### Worked example: short and four-term dimension counts

**Part (a) Short exact sequence.** Suppose $0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$ is exact over $\mathbb{R}$ with $\dim U = 4$ and $\dim W = 7$. Then $\dim V = \dim U + \dim W = 4 + 7 = 11$, and the alternating sum is $4 - 11 + 7 = 0$. If instead $\dim V = 9$ and $\dim U = 3$, then $\dim W = 9 - 3 = 6$.

**Part (b) Four-term bounded exact sequence.** Consider the sequence over $\mathbb{R}$:

$$0 \to \mathbb{R} \xrightarrow{T_3} \mathbb{R}^3 \xrightarrow{T_2} \mathbb{R}^4 \xrightarrow{T_1} \mathbb{R}^2 \to 0$$

with $T_3(x) = (x, x, 0)$, $T_2(a, b, c) = (a - b, c, 0, 0)$ and $T_1(p, q, r, s) = (r, s)$.

**Step 1 (verify exactness and ranks).**
- At $\mathbb{R}$: $T_3(x) = (0, 0, 0)$ forces $x = 0$, so $\ker T_3 = \{0\}$ and $\dim\mathrm{im}\,T_3 = 1$.
- At $\mathbb{R}^3$: $T_2(a, b, c) = (0, 0, 0, 0)$ if and only if $a = b$ and $c = 0$, which is $\{(a, a, 0) : a \in \mathbb{R}\} = \mathrm{im}\,T_3$. Hence $\ker T_2 = \mathrm{im}\,T_3$ (dimension 1). For any $(p, q, 0, 0) \in \mathbb{R}^4$, $T_2(p, 0, q) = (p, q, 0, 0)$, so $\mathrm{im}\,T_2 = \{(p, q, 0, 0) : p, q \in \mathbb{R}\}$ (dimension 2).
- At $\mathbb{R}^4$: $T_1(p, q, r, s) = (0, 0)$ if and only if $r = 0$ and $s = 0$, so $\ker T_1 = \mathrm{im}\,T_2$ (dimension 2).
- At $\mathbb{R}^2$: for any $(r, s) \in \mathbb{R}^2$, $T_1(0, 0, r, s) = (r, s)$, so $\mathrm{im}\,T_1 = \mathbb{R}^2$ (dimension 2).

**Step 2 (check rank-nullity telescoping and Euler characteristic).** Writing $\dim V_k = \dim\ker T_k + \dim\mathrm{im}\,T_k$ at each space gives $1 = 0 + 1$, $3 = 1 + 2$, $4 = 2 + 2$ and $2 = 2 + 0$. The Euler characteristic is

$$\chi = \dim V_0 - \dim V_1 + \dim V_2 - \dim V_3 = 2 - 4 + 3 - 1 = 0.$$

Reversing the sign order from left to right gives $1 - 3 + 4 - 2 = 0$, which vanishes as well because $-\chi = 0$.

## Splitting

To describe how a short exact sequence decomposes its middle space, recall two constructions of direct sums over $\mathbb{F}$. Two subspaces $A, B \subseteq V$ form an **internal direct sum**, written $V = A \oplus B$, when $A + B = V$ and $A \cap B = \{0\}$; equivalently, every $v \in V$ decomposes uniquely as $v = a + b$ with $a \in A$ and $b \in B$. The **external direct sum** $U \oplus W$ is the vector space of ordered pairs $(u, w)$ ($u \in U$, $w \in W$) with componentwise addition and scalar multiplication.

Let $0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$ be a short exact sequence of vector spaces over $\mathbb{F}$.

- A **section** (or right inverse) of $\pi$ is a linear map $s : W \to V$ such that $\pi \circ s = \mathrm{id}_W$, meaning $\pi(s(w)) = w$ for all $w \in W$.
- A **retraction** (or left inverse) of $i$ is a linear map $r : V \to U$ such that $r \circ i = \mathrm{id}_U$, meaning $r(i(u)) = u$ for all $u \in U$.
- The sequence **splits** if there is a linear isomorphism $\Phi : U \oplus W \to V$ compatible with $i$ and $\pi$, meaning $\Phi(u, 0) = i(u)$ for all $u \in U$ and $\pi(\Phi(u, w)) = w$ for all $(u, w) \in U \oplus W$.

As proved in the theorem below, existence of a section, existence of a retraction and splitting are equivalent for any short exact sequence of vector spaces, and **every short exact sequence of finite-dimensional vector spaces splits**: pick a basis $\{w_1, \dots, w_m\}$ of $W$ (empty if $W = \{0\}$), choose any preimage $v_j \in V$ with $\pi(v_j) = w_j$ using surjectivity of $\pi$ and extend $s(w_j) = v_j$ linearly to $W$. Then $V = \mathrm{im}\,i \oplus \mathrm{im}\,s \cong U \oplus W$, so the quotient $W \cong V/\mathrm{im}\,i$ is realized as a direct summand $\mathrm{im}\,s$ of $V$. (Over infinite-dimensional vector spaces the same argument holds once a basis of $W$ is chosen via the Axiom of Choice.)

Crucially, a splitting is **not unique** whenever $U \neq \{0\}$ and $W \neq \{0\}$: different choices of preimages $v_j$ produce different sections $s$, different complementary subspaces $\mathrm{im}\,s$ and different retractions $r$.

### Worked example: building two sections and retractions

Return to the short exact sequence over $\mathbb{R}$ from the Exactness section:

$$0 \to \mathbb{R}^2 \xrightarrow{i} \mathbb{R}^3 \xrightarrow{\pi} \mathbb{R} \to 0, \qquad i(x, y) = (x, y, x + y), \qquad \pi(a, b, c) = a + b - c.$$

**Step 1 (build a first section $s_1$).** Choose the basis $\{1\}$ of $W = \mathbb{R}$. We need a vector $v_1 \in \mathbb{R}^3$ with $\pi(v_1) = 1$. Taking $v_1 = (0, 0, -1)$ gives $\pi(0, 0, -1) = 0 + 0 - (-1) = 1$, so define $s_1 : \mathbb{R} \to \mathbb{R}^3$ by

$$s_1(w) = (0, 0, -w).$$

Check $\pi(s_1(w)) = \pi(0, 0, -w) = w$ for all $w \in \mathbb{R}$, so $\pi \circ s_1 = \mathrm{id}_{\mathbb{R}}$.

**Step 2 (decompose $\mathbb{R}^3$ and find the paired retraction $r_1$).** The section gives $\mathbb{R}^3 = \mathrm{im}\,i \oplus \mathrm{im}\,s_1$, where $\mathrm{im}\,i = \{(x, y, x + y) : x, y \in \mathbb{R}\}$ (dimension 2) and $\mathrm{im}\,s_1 = \{(0, 0, t) : t \in \mathbb{R}\}$ (dimension 1). For any $(a, b, c) \in \mathbb{R}^3$,

$$(a, b, c) - s_1(\pi(a, b, c)) = (a, b, c) - (0, 0, c - a - b) = (a, b, a + b) = i(a, b).$$

Hence the paired retraction is $r_1(a, b, c) = (a, b)$, which satisfies $r_1(i(x, y)) = (x, y)$ and $\ker r_1 = \mathrm{im}\,s_1$. On the concrete vector $v = (2, 3, 1)$: $\pi(2, 3, 1) = 2 + 3 - 1 = 4$, $s_1(4) = (0, 0, -4)$ and $r_1(2, 3, 1) = (2, 3)$, giving the unique decomposition

$$(2, 3, 1) = i(2, 3) + s_1(4) = (2, 3, 5) + (0, 0, -4).$$

**Step 3 (build a second section $s_2$ to show non-uniqueness).** Choose a different preimage $v_2 = (1, 0, 0)$ (check: $\pi(1, 0, 0) = 1 + 0 - 0 = 1$). This yields $s_2(w) = (w, 0, 0)$ with $\mathrm{im}\,s_2 = \{(t, 0, 0) : t \in \mathbb{R}\} \neq \mathrm{im}\,s_1$. Subtracting $s_2(\pi(a, b, c)) = (a + b - c, 0, 0)$ from $(a, b, c)$ leaves $(c - b, b, c) = i(c - b, b)$, so the paired retraction is $r_2(a, b, c) = (c - b, b)$. Check $r_2(i(x, y)) = ((x + y) - y, y) = (x, y)$. On the same vector $v = (2, 3, 1)$, $s_2(4) = (4, 0, 0)$ and $r_2(2, 3, 1) = (-2, 3)$, giving a different decomposition

$$(2, 3, 1) = i(-2, 3) + s_2(4) = (-2, 3, 1) + (4, 0, 0).$$

## Theorem (Dimension and splitting for exact sequences)

Let $\mathbb{F}$ be a field.

**1. Alternating dimension sum.** Let $n \ge 0$ be an integer and let $0 \to V_n \xrightarrow{T_n} V_{n-1} \to \cdots \xrightarrow{T_1} V_0 \to 0$ (read as $0 \to V_0 \to 0$ when $n = 0$) be an exact sequence of **finite-dimensional** vector spaces and linear maps over $\mathbb{F}$. Then

$$\sum_{k=0}^{n} (-1)^k \dim V_k = 0.$$

In particular, for any short exact sequence $0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$ of finite-dimensional vector spaces over $\mathbb{F}$, $\dim V = \dim U + \dim W$.

**2. Splitting equivalence and existence.** Let $0 \to U \xrightarrow{i} V \xrightarrow{\pi} W \to 0$ be a short exact sequence of vector spaces over $\mathbb{F}$. The following are equivalent:

- (a) $\pi$ admits a linear section $s : W \to V$ ($\pi \circ s = \mathrm{id}_W$).
- (b) $i$ admits a linear retraction $r : V \to U$ ($r \circ i = \mathrm{id}_U$).
- (c) There exists a linear isomorphism $\Phi : U \oplus W \to V$ with $\Phi(u, 0) = i(u)$ for all $u \in U$ and $\pi(\Phi(u, w)) = w$ for all $(u, w) \in U \oplus W$.

When $W$ is finite-dimensional, a linear section $s$ always exists, so every short exact sequence of finite-dimensional vector spaces over $\mathbb{F}$ splits.

## Proof

**Part 1 (Alternating dimension sum).** Let $T_{n+1} : 0 \to V_n$ and $T_0 : V_0 \to 0$ denote the unique zero maps at the ends, so $\mathrm{im}\,T_{n+1} = \{0\}$, $\ker T_0 = V_0$ and $\mathrm{im}\,T_0 = \{0\}$. Write $r_j = \dim\mathrm{im}\,T_j$ for $0 \le j \le n + 1$; then $r_0 = 0$ and $r_{n+1} = 0$.

For each $k \in \{0, 1, \dots, n\}$, $V_k$ is finite-dimensional, so rank-nullity applied to $T_k : V_k \to V_{k-1}$ (for $k \ge 1$) and the identity $\dim V_0 = \dim\ker T_0 + \dim\mathrm{im}\,T_0 = \dim V_0 + 0$ (for $k = 0$) both give

$$\dim V_k = \dim\ker T_k + \dim\mathrm{im}\,T_k.$$

Exactness at $V_k$ states $\ker T_k = \mathrm{im}\,T_{k+1}$, so $\dim\ker T_k = r_{k+1}$ and hence $\dim V_k = r_{k+1} + r_k$ for every $k \in \{0, 1, \dots, n\}$. Substituting into the alternating sum telescopes consecutive terms:

$$\sum_{k=0}^{n} (-1)^k \dim V_k = \sum_{k=0}^{n} (-1)^k (r_{k+1} + r_k) = (-1)^n r_{n+1} + r_0 = 0 + 0 = 0.$$

Setting $n = 2$ with $V_2 = U$, $V_1 = V$ and $V_0 = W$ yields $\dim W - \dim V + \dim U = 0$, hence $\dim V = \dim U + \dim W$.

**Part 2 (Splitting equivalence and existence).**

*(a) implies (c) and (b).* Suppose $s : W \to V$ is linear with $\pi \circ s = \mathrm{id}_W$. Define $\Phi : U \oplus W \to V$ by $\Phi(u, w) = i(u) + s(w)$. Then $\Phi$ is linear, $\Phi(u, 0) = i(u)$ and $\pi(\Phi(u, w)) = \pi(i(u)) + \pi(s(w)) = 0 + w = w$ because $\mathrm{im}\,i = \ker\pi$.

- *Injectivity of $\Phi$:* if $i(u) + s(w) = 0$, applying $\pi$ gives $0 = \pi(i(u)) + \pi(s(w)) = w$. Then $i(u) = -s(0) = 0$, and injectivity of $i$ gives $u = 0$.
- *Surjectivity of $\Phi$:* for any $v \in V$, set $w = \pi(v)$ and $v' = v - s(w)$. Then $\pi(v') = \pi(v) - (\pi \circ s)(\pi(v)) = \pi(v) - \pi(v) = 0$, so $v' \in \ker\pi = \mathrm{im}\,i$. Hence $v' = i(u)$ for a unique $u \in U$ (uniqueness by injectivity of $i$), giving $v = i(u) + s(w) = \Phi(u, w)$.

Thus $\Phi$ is a linear isomorphism, proving (c), and $V = \mathrm{im}\,i \oplus \mathrm{im}\,s$. Composing the linear inverse $\Phi^{-1}(v) = (u, \pi(v))$ with projection onto the first coordinate $U$ defines a linear map $r : V \to U$ satisfying $i(r(v)) = v - s(\pi(v))$. For any $u \in U$, $i(r(i(u))) = i(u) - s(\pi(i(u))) = i(u) - s(0) = i(u)$, so injectivity of $i$ yields $r(i(u)) = u$, proving (b).

*(c) implies (a).* Given a compatible isomorphism $\Phi : U \oplus W \to V$, define $s(w) = \Phi(0, w)$. Then $s$ is linear and $\pi(s(w)) = \pi(\Phi(0, w)) = w$ for all $w \in W$.

*(b) implies (a).* Suppose $r : V \to U$ is linear with $r \circ i = \mathrm{id}_U$. Consider the restriction $\tilde{\pi} = \pi|_{\ker r} : \ker r \to W$.

- *Injectivity of $\tilde{\pi}$:* if $v \in \ker\tilde{\pi} = \ker\pi \cap \ker r$, then $v \in \ker\pi = \mathrm{im}\,i$, so $v = i(u)$ for some $u \in U$. Since $v \in \ker r$, $u = r(i(u)) = r(v) = 0$, hence $v = i(0) = 0$.
- *Surjectivity of $\tilde{\pi}$:* given any $w \in W$, surjectivity of $\pi$ gives $v \in V$ with $\pi(v) = w$. Set $v' = v - i(r(v))$. Then $r(v') = r(v) - (r \circ i)(r(v)) = 0$, so $v' \in \ker r$, and $\tilde{\pi}(v') = \pi(v) - \pi(i(r(v))) = w - 0 = w$.

Hence $\tilde{\pi} : \ker r \to W$ is a linear isomorphism. Defining $s : W \to V$ by $s(w) = \tilde{\pi}^{-1}(w) \in \ker r \subseteq V$ yields a linear map with $\pi(s(w)) = \tilde{\pi}(\tilde{\pi}^{-1}(w)) = w$, proving (a).

*Existence when $W$ is finite-dimensional.* If $W = \{0\}$, the zero map $s : 0 \to V$ satisfies $\pi \circ s = \mathrm{id}_0$. Otherwise choose a basis $\{w_1, \dots, w_m\}$ of $W$ ($m \ge 1$). Because $\pi : V \to W$ is surjective, each $w_j$ has at least one preimage $v_j \in V$ with $\pi(v_j) = w_j$. Let $s : W \to V$ be the unique linear map determined on the basis by $s(w_j) = v_j$. For any $w = \sum_{j=1}^{m} c_j w_j \in W$,

$$\pi(s(w)) = \pi\left(\sum_{j=1}^{m} c_j v_j\right) = \sum_{j=1}^{m} c_j \pi(v_j) = \sum_{j=1}^{m} c_j w_j = w,$$

so $\pi \circ s = \mathrm{id}_W$.

## Counterexamples

Each counterexample below drops one hypothesis or tests a false converse while keeping all other hypotheses valid.

1. **$T_k \circ T_{k+1} = 0$ does not imply exactness.** Consider $0 \to \mathbb{R} \xrightarrow{i} \mathbb{R}^3 \xrightarrow{\pi} \mathbb{R} \to 0$ with $i(x) = (x, 0, 0)$ and $\pi(a, b, c) = c$. Here $i$ is injective, $\pi$ is surjective and $\pi(i(x)) = \pi(x, 0, 0) = 0$, so $\mathrm{im}\,i \subseteq \ker\pi$. However, $\mathrm{im}\,i = \{(x, 0, 0) : x \in \mathbb{R}\}$ (dimension 1) is strictly smaller than $\ker\pi = \{(a, b, 0) : a, b \in \mathbb{R}\}$ (dimension 2): the vector $(0, 1, 0)$ lies in $\ker\pi \setminus \mathrm{im}\,i$. Exactness fails at $\mathbb{R}^3$, and $1 - 3 + 1 = -1 \neq 0$.

2. **Matching dimensions plus injectivity and surjectivity do not imply exactness without $\pi \circ i = 0$.** Consider $0 \to \mathbb{R}^2 \xrightarrow{f} \mathbb{R}^3 \xrightarrow{g} \mathbb{R} \to 0$ with $f(x, y) = (x, y, 0)$ and $g(a, b, c) = a$. Here $f$ is injective, $g$ is surjective and $\dim\mathbb{R}^2 + \dim\mathbb{R} = 2 + 1 = 3 = \dim\mathbb{R}^3$. Yet $g(f(1, 0)) = g(1, 0, 0) = 1 \neq 0$, so $\mathrm{im}\,f \nsubseteq \ker g$ and the sequence is not exact at $\mathbb{R}^3$. (If $g \circ f = 0$ also holds, then $\mathrm{im}\,f \subseteq \ker g$ between finite-dimensional spaces of the same dimension $\dim U = \dim V - \dim W$, which does force $\mathrm{im}\,f = \ker g$.)

3. **Dropping the flanking zero spaces breaks the alternating dimension sum.** Consider $\mathbb{R}^2 \xrightarrow{f} \mathbb{R}^2 \xrightarrow{g} \mathbb{R}^2$ with $f(x, y) = (x, 0)$ and $g(a, b) = (b, 0)$. The only interior space is the middle $\mathbb{R}^2$, where $\mathrm{im}\,f = \{(x, 0) : x \in \mathbb{R}\} = \ker g$, so this finite sequence is exact. Nevertheless, its alternating dimension sum is $2 - 2 + 2 = 2 \neq 0$, because $f$ is not injective and $g$ is not surjective (there are no zero spaces bounding the ends).

4. **Dropping finite-dimensionality breaks finite dimension counting.** Let $\mathbb{R}[x]$ be the real vector space of all polynomials in $x$. Define $i : \mathbb{R} \to \mathbb{R}[x]$ by $i(c) = c$ (constant polynomial) and $\pi : \mathbb{R}[x] \to \mathbb{R}[x]$ by $\pi(a_0 + a_1 x + \cdots + a_d x^d) = a_1 + a_2 x + \cdots + a_d x^{d-1}$ for $d \ge 1$ and $\pi(a_0) = 0$. Then $i$ is injective, $\ker\pi = \{a_0 : a_0 \in \mathbb{R}\} = \mathrm{im}\,i$ and $\pi$ is surjective because $\pi(x\,q(x)) = q(x)$ for every $q \in \mathbb{R}[x]$. Thus $0 \to \mathbb{R} \xrightarrow{i} \mathbb{R}[x] \xrightarrow{\pi} \mathbb{R}[x] \to 0$ is exact (and even splits via $s(q) = x\,q(x)$), yet no finite integer identity $\dim V = \dim U + \dim W$ applies because $\mathbb{R}[x]$ is infinite-dimensional.

## Common mistakes

- **Stopping after checking $T_k \circ T_{k+1} = 0$.** Showing $T_k \circ T_{k+1} = 0$ proves only $\mathrm{im}\,T_{k+1} \subseteq \ker T_k$. As Counterexample 1 demonstrates, $\ker T_k$ can still be strictly larger than $\mathrm{im}\,T_{k+1}$. Always prove the reverse inclusion $\ker T_k \subseteq \mathrm{im}\,T_{k+1}$ as well (either by constructing a preimage for an arbitrary kernel vector, or in finite dimensions by verifying $\dim\mathrm{im}\,T_{k+1} = \dim\ker T_k$).
- **Reversing the section identity ($\pi \circ s = \mathrm{id}_W$ vs $s \circ \pi = \mathrm{id}_V$).** A section $s : W \to V$ is a *right* inverse to $\pi$, never a left inverse unless $U = \{0\}$. The reversed composition $s \circ \pi : V \to V$ satisfies $(s \circ \pi)^2 = s \circ (\pi \circ s) \circ \pi = s \circ \pi$ and projects $V$ onto $\mathrm{im}\,s$ along $\ker\pi = \mathrm{im}\,i$. In the Splitting example above, $s_1(\pi(2, 3, 1)) = (0, 0, -4) \neq (2, 3, 1)$.
- **Assuming a splitting is canonical, or assuming dimension arithmetic implies exactness.** Even though every short exact sequence of finite-dimensional vector spaces splits, the complementary subspace $\mathrm{im}\,s$ depends on the chosen section ($s_1$ and $s_2$ above gave distinct complements). Similarly, $\dim V = \dim U + \dim W$ is necessary for exactness of a finite-dimensional short exact sequence, never sufficient on its own (Counterexample 2).

## Related concepts

This lesson builds directly on **Quotient spaces** (where every subspace $U \subseteq V$ yields the canonical short exact sequence $0 \to U \xrightarrow{\iota} V \xrightarrow{\pi} V/U \to 0$ and the first isomorphism theorem gives $V/\ker\pi \cong W$). It reformulates **The rank-nullity theorem** and **Kernel and image of a linear map** via the short exact sequence $0 \to \ker T \xrightarrow{\iota} V \xrightarrow{T} \mathrm{im}\,T \to 0$, and it connects to **Direct sums** through the splitting $V = \mathrm{im}\,i \oplus \mathrm{im}\,s$, where a paired section $s$ and retraction $r$ produce complementary projections $i \circ r$ and $s \circ \pi$ satisfying $i \circ r + s \circ \pi = \mathrm{id}_V$.
