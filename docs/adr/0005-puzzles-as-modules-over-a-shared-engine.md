# Puzzles are modules over a shared engine, not modes of the 3×3

Cubular is adding Puzzles beyond the 3×3: the 2×2 now, and the Mirror Cube, 4×4, Pyraminx and Megaminx later. Each Puzzle is its own module, one package per language, holding its own definition, Method, view and controls. The modules sit on a shared engine that handles what every Puzzle has in common: a Puzzle's state is its Stickers' colors, a Move reorders them, and the Puzzle is solved when every face is one color. We first built the 2×2 the other way, as a corners-only mode of the 3×3 engine (#45). That approach leaked into every layer. It needed frozen phantom Pieces and Stickers, and the same "is this the 2×2" branch in the model, the solver, the move queue and the renderer. It still reported a solved 2×2 as unsolved after `U D'`, because it measured "solved" against phantom centers that never move.

Each Puzzle's definition is written once, in Go. Its Go package describes the geometry, and `go generate` writes the result as JSON that the Puzzle's web module imports. The JSON lists the Stickers, the Pieces, the Layers with their axes and angles, and how each Move reorders the Stickers. This narrows ADR 0002: the engine still exists in both languages and is checked by the shared test cases, but no Puzzle's definition is written twice.

The engine is designed against only the 2×2 and 3×3, so it could easily end up shaped like a cube. To guard against that, a definition-only Pyraminx runs under the engine tests. It has no view and no Method, and it isn't registered. The last consequence below records how the other planned Puzzles fit.

## Consequences

- **One id per Puzzle.** It is `3x3` and `2x2` for now, and later `4x4`, `pyraminx`, `megaminx` and `mirror`. The same id appears in code, in the `type` of a solve request and a Snapshot, in the route `/app/<id>`, and in a saved Session. `/app` still opens the 3×3. A missing `type` reads as `3x3`, so every existing share link still opens.
- **Registries.** Go and TypeScript each keep a registry of Puzzles by id. No code outside a Puzzle's own module checks which Puzzle it is handling. The server sends solve requests and Snapshot validation through the registry. There is no endpoint that lists Puzzles, because the browser ships every Puzzle's module anyway.
- **Methods.** Every Puzzle ships with a staged Method (ADR 0001). The Stage machinery is shared, and each Puzzle's Method uses it. ADR 0006 makes each Method a configured list of shared Stage components, and settles how Puzzles share code: through components, never through each other's modules.
- **Views.** The shared scene animates Turns, handles dragging and snapping to the Puzzle's own rotations, picks Stickers, and dims the Pieces outside the current Stage. Each Puzzle supplies its Piece and Sticker shapes, its no-WebGL picture, its notation sheet, and its Scramble rules. Scrambles are random Moves generated in the browser.
- **Controls.** The Turn an arrow key makes is worked out from the definition and the camera: it is the Layer through the selected Sticker that moves it most nearly that way on screen. A Puzzle overrides this only where the result feels wrong. The 3×3's existing control tests are the bar the default must meet.
- **How later Puzzles fit.**
  - *4×4:* inner Layers, and wide Turns whose Layer is two slabs deep. It has no fixed centers, which the "every face is one color" check never relied on. Its Method needs reduction and parity Stages.
  - *Pyraminx:* four triangular faces, Layers that turn by thirds, tips that are one-Piece Layers, and 12 Puzzle rotations.
  - *Megaminx:* twelve pentagonal faces, Layers that turn by fifths, and 60 Puzzle rotations.
  - *Mirror Cube:* the 3×3's definition with a view of its own.

## Considered Options

- **Modes of the 3×3 engine**, as built in #45: rejected for the reasons above.
- **Model code for each Puzzle in both languages:** rejected. It doubles each Puzzle's model code and lets the two copies drift apart.
- **Fully data-driven Puzzles with a generic renderer:** rejected. A renderer for arbitrary shapes is a large project, and a staged Method can't be expressed as data.
- **Hand-written definition data files:** rejected. Definitions come naturally from loops over faces and rows, which code expresses better than data.
