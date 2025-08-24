# proof-of-reserves

A small proof-of-reserves tool in Go, built around a multi-asset Merkle sum tree.

After the exchange collapses of 2022 a lot of exchanges started publishing "proof of reserves". Most of them use some variant of the same idea: commit to every customer balance in a Merkle tree whose nodes also carry sums, publish the root, and give each customer a path so they can check they were counted. I wanted to understand the details (and the ways it goes wrong) well enough to build one myself, so this is that.

To be clear up front: **this is a Merkle sum tree, not a zk-SNARK.** It's the approach from the original Maxwell/Todd proposal with the known fixes applied. It hides customer IDs and most balances, but it is not zero-knowledge, and it only proves part of what people usually mean by "proof of reserves". See [what it does and doesn't prove](#what-it-does-and-doesnt-prove).

## How it works

Three steps:

1. **Liabilities** - `por build` takes a CSV of customer balances and builds the tree. It publishes `root.json` (root hash + per-asset totals) and writes one proof file per customer.
2. **Inclusion** - each customer runs `por verify` with their own proof and the public root. If the exchange left them out or understated their balance, the check fails.
3. **Reserves** - `por reserves` compares the committed totals with a list of wallet balances and prints a coverage ratio per asset.

### The tree

```
              root: H(0x02 | hL | hR | sumsL | sumsR), sums = sumsL + sumsR
             /                                                        \
     node ...                                                          node ...
     /    \
 leaf      leaf: H(0x01 | H(0x00 | len(id) | id | nonce) | balances), sums = balances
```

Design choices, and why:

- **Multi-asset.** Every node carries one sum per asset, so one tree covers BTC, ETH, USDT etc. and a customer gets one proof.
- **Salted user commitment.** A leaf commits to `H(userID || nonce)` with a 32-byte random nonce only that user receives. Sibling hashes in someone else's proof reveal nothing about who you are.
- **Domain separation.** User commitments, leaves and inner nodes use different prefix bytes, so a leaf can never be reinterpreted as an inner node.
- **Both children's sums go into the parent hash**, not just their total. Hashing only the total is the classic flaw in the first sum tree proposal: the prover can shift value between two siblings without changing the parent.
- **Integers only, unsigned, overflow-checked.** Balances are `uint64` in the smallest unit (satoshi, gwei, micro-USDT). Negative balances are rejected at input, because a negative leaf is the easiest way to cancel out real liabilities. Every addition, in the builder and in the verifier, fails on overflow.
- **Shuffled leaves.** Input order often means something (signup date, account id). Leaves are shuffled before building.
- **Padding.** The leaf count is padded to a power of two with zero-balance leaves that have their own random commitments, so from the outside they look like empty accounts and the tree depth only leaks a rough upper bound on the user count.
- **Amounts as strings in JSON**, so a JS verifier doesn't silently round anything above 2^53.

`uint64` is a real constraint for ETH: in wei it overflows at about 18.4 ETH, which is why the example uses gwei. I went with `uint64` over `big.Int` because the tree hashes fixed-width values and the builder stays allocation-light. Reserves are summed with `big.Int` since they're not part of the tree.

Build performance (`make bench`, 3 assets, laptop): 1M users builds in under a second and ~325 MB, with a handful of allocations total. Generating and checking one proof takes a few microseconds.

## Quickstart

Needs Go 1.23+.

```sh
make build
./bin/por build    --in examples/balances.csv --out tree/
./bin/por verify   --proof tree/proofs/alice.json --root tree/root.json
./bin/por reserves --liabilities tree/root.json --reserves examples/reserves.json
```

`--seed <hex>` on `build` makes the output reproducible, which is handy for tests and demos. Don't use it for anything you publish: if the seed is known, so are the nonces, and user IDs can be brute-forced out of the leaves.

### Example output

```
$ ./bin/por build --in examples/balances.csv --out tree/
users:     10 (16 leaves, depth 4)
root:      8de8c4cf4de5b48900993c637e141372d9fa65029784134383b5ae8d71f33734
total BTC   4810100000
total ETH   39500000000
total USDT  7473500000
wrote tree/root.json and 10 proofs to tree/proofs

$ ./bin/por verify --proof tree/proofs/alice.json --root tree/root.json
OK: alice is included in root 8de8c4cf4de5b48900993c637e141372d9fa65029784134383b5ae8d71f33734
  BTC   150000000
  ETH   2500000000
  USDT  120000000

# bump alice's BTC balance by one satoshi in her proof file
$ ./bin/por verify --proof tree/proofs/alice.json --root tree/root.json
por: proof for "alice" is INVALID: sumtree: proof does not match root

$ ./bin/por reserves --liabilities tree/root.json --reserves examples/reserves.json
root 8de8c4cf4de5b48900993c637e141372d9fa65029784134383b5ae8d71f33734, reserves as of 2025-07-28T00:00:00Z
  asset  liabilities     reserves  coverage
    BTC   4810100000   5100000000   106.03%     ok
    ETH  39500000000  40300000000   102.03%     ok
   USDT   7473500000   7250000000    97.01%  SHORT
por: 1 asset(s) not fully covered
```

The example reserves are deliberately short on USDT; `por reserves` exits non-zero when any asset is under 100%.

`root.json` is small:

```json
{
  "root_hash": "8de8c4cf4de5b48900993c637e141372d9fa65029784134383b5ae8d71f33734",
  "assets": ["BTC", "ETH", "USDT"],
  "totals": ["4810100000", "39500000000", "7473500000"],
  "leaf_count": 16
}
```

`examples/reserves.json` is a static snapshot with testnet-style addresses and made-up numbers. There are no chain calls in here; see below.

Tests: `make test` (includes tampered proofs, wrong balances, overflow, odd leaf counts, seeded determinism and a randomized property test).

## What it does and doesn't prove

What a customer gets from a valid proof:

- their exact balances were included in the tree the root commits to
- nothing in the path was negative, and no sum overflowed
- the published totals are the true sum of the tree (the hash commits to every sum on the way up)

What it **doesn't** prove:

- **The exchange can omit users.** A user who never checks their proof can be left out, and the totals shrink accordingly. The whole scheme relies on enough customers verifying. Large, dormant accounts are the obvious ones to drop.
- **That the reserves are really controlled by the exchange.** `por reserves` only adds up the balances in a file. A real audit needs signed messages from each address (or a UTXO/ownership proof) at the same block height as the liability snapshot. Borrowed coins for the day of the snapshot also look fine.
- **Off-chain liabilities.** Loans, other creditors, anything not in the customer balance export.
- **Privacy of totals and neighbours.** The per-asset totals are public by design, and your proof shows the sums of the sibling subtrees, including your immediate neighbour's exact balance. Fine for a toy, not great for an exchange.
- **Consistency over time.** Each snapshot stands alone; nothing links today's tree to last month's.

## What I'd do next

- **zk version.** Replace the sum checks with a circuit that proves every leaf is in range (non-negative, below some bound) and that the root is the sum of all leaves, without publishing sums along the path. That fixes the neighbour-balance leak and hides the totals behind a commitment. Something like the Summa or zkLedger designs, or a plonky2/gnark circuit over a Poseidon tree.
- Signed address ownership proofs on testnet and a block-height-pinned reserves snapshot.
- A tiny static JS verifier, so a customer doesn't need to trust a binary from the exchange.
- `big.Int` or 128-bit sums, to support wei natively.

## License

MIT
