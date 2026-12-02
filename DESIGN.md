# Design

## Layers and Tiles

A world holds two layer stacks that grow in opposite directions, like video and
audio tracks in a video editor:

- Image layers grow upward (0, 1, 2, ...) and hold visual tiles.
- Interaction layers grow downward (-1, -2, ...) and hold gameplay interactions.

Layers are added on demand instead of being pre-created by default.

In edit mode, interaction layers draw on top of image layers so upper image
layers do not hide them. In play mode, interaction layers are hidden.

Common operations across all layer types go through a shared layer abstraction.
Type-specific tile operations stay on each concrete layer and its edit mode.

## Modes and Editing

Normal mode handles operations that do not depend on a specific tile type:
moving the cursor, switching layers, copying and pasting positions, clearing
tiles, and splitting shared tiles.

Switching layers stays in normal mode so browsing layers does not jump between
screens. Entering edit mode opens the editor for the current layer type:

- Image layer opens zoom mode to edit pixels.
- Interaction layer opens an interaction edit mode.

Each edit mode owns its typed tile access so normal mode stays independent of
concrete tile types.

## Interactions and Dialogue

An interaction tile holds per-cell gameplay behavior on the world map.

- Direct tile properties: simple flags like blocking live directly on the
  interaction tile. In play mode, movement into a blocked cell is prevented.
- Linking from the world map: an interaction tile links to a dialogue map
  entry point instead of storing the full dialogue inside one world cell.

Dialogue is planned as its own 2D tile grid, similar to how character sprites
use a 2D tile grid:

- Normal lines flow left to right. Finishing a line moves right to the next
  tile automatically.
- Short branches spread vertically on the same 2D grid, and each branch
  continues to the right on its own row.
- Large or reusable branches open a nested 2D dialogue grid from a tile. When
  the nested grid ends, flow returns to the next tile to the right on the
  parent grid.
- Merging back or looping can use routing (direction) tiles or jump (portal)
  tiles inside the dialogue grid.
