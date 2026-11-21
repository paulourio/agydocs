# Query Complexity Bounds for Unstructured Search

Consider a Boolean function $f: \{0,1\}^N \to \{0,1\}$ accessed through a unitary phase oracle $O_k$. Classical algorithms inspect $\Omega(N)$ entries in the worst case; quantum search succeeds in $O(\sqrt{N})$ queries.

Let $|\psi^t\rangle$ denote the algorithm state after $t$ queries to the empty oracle, and let $|\psi_k^t\rangle$ denote the state when index $k$ is marked. Each oracle call changes the amplitude on $|k\rangle$ by at most $2|\alpha_{k,t}|$.

$$
\frac{1}{N} \sum_{k=1}^{N} \||\psi_k^T\rangle - |\psi^T\rangle\|^2 \le \frac{4T^2}{N}
$$

Applying the triangle inequality and Cauchy-Schwarz over $T$ queries yields the upper bound above. Distinguishing each marked input with constant probability requires the average squared distance to be $\Omega(1)$. Thus $T$ satisfies $T = \Omega(\sqrt{N})$. This bound matches Grover search up to constant factors.
