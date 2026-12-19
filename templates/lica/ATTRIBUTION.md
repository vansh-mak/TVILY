# LICA layout attribution

The layouts in this directory are adaptations of the [LICA Dataset](https://github.com/lica-world/lica-dataset) by LICA WORLD, published under [Creative Commons Attribution 4.0 International](https://creativecommons.org/licenses/by/4.0/).

The dataset accompanies *LICA: Layered Image Composition Annotations for Graphic Design Research* by Elad Hirsch, Shubham Yadav, Mohit Garg, and Purvanshi Mehta. See the [paper](https://arxiv.org/abs/2603.16098) and [dataset files](https://huggingface.co/datasets/lica-world/lica-dataset).

TVILY extracts selected image positions, dimensions, rotations, and order, together with text content and styling metadata. It scales coordinates to a 1080 × 1350 canvas, assigns photo roles, and supplies its own background and uploaded photos. Source font names are recorded and styles are mapped to bundled fonts. Original graphics and image assets are omitted. Each template records its source layout ID in its `source` field.
