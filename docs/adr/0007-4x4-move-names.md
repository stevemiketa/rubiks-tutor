# The 4×4's Move names follow WCA notation, with SiGN's for Inner slabs

The 4×4 names its Turns the way WCA notation does where WCA has a name, and the way SiGN notation does where it doesn't:

- face Turns `R L U D F B`
- Wide Turns two slabs deep, `Rw Lw Uw Dw Fw Bw`, and three slabs deep, `3Rw 3Lw 3Uw 3Dw 3Fw 3Bw`
- each Inner slab alone, `2R 2L 2U 2D 2F 2B`
- the two Inner slabs together, `M E S`, turning as L, D and F, as the 3×3's do
- each with `'` and `2`, and the Puzzle rotations `x y z`

Every kind of Turn exists in all six directions, because the engine needs every Move to still be a Move after any Puzzle rotation. These names are permanent: a Snapshot stores its Moves as notation and is kept forever (ADR 0003), so renaming a Move would break every share link that uses it.

## Considered Options

- **Lowercase, such as `r`, for an Inner slab or a Wide Turn.** Rejected because tutorials disagree on which it means, and well-known parity Algorithms are printed both ways.
- **WCA names only.** Rejected because WCA has no name for a single Inner slab, and an arrow on an inner column has to make one Move.
- **No `M E S`, as on the 2×2.** Rejected once the 4×4's controls could select the two Inner slabs together, which made a Turn that needed a name.
