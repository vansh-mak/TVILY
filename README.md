# TVILY

TVILY creates photo collages from uploaded images and structured layouts adapted from the LICA dataset.

Try [TVILY live](https://tvily.onrender.com).

## Run locally

From the project root, using Go 1.26.5 or later

```powershell
go run .
```

Open [TVILY locally](http://localhost:8080). Choose 2 to 6 JPEG, PNG or WebP photos, select a layout, and describe the desired background. The browser shows the result and offers a PNG download. Photos are cropped centrally to fill their assigned rectangles. The upload limit is 50 MB in total.

## Typography

The active LICA layouts include `text_layers` with their own positions and styles. Choose a layout to edit its text fields. Blank fields hide those layers. TVILY maps source font weights and styles to its bundled fonts. The importer can refresh the metadata with `python tools/import_lica.py path/to/layouts --enrich-existing`.

Add an optional title in the browser and choose its font style and color. Titles appear centered near the top of the collage. Templates can also define `text_layers` with `text`, `x`, `y`, `width`, `height`, `font`, `size`, `color`, `align`, `rotation` and `line_spacing`. Coordinates and sizes use canvas pixels, rotation uses counterclockwise degrees, and line spacing is a multiplier. Supported fonts are `regular`, `bold`, `italic` and `mono`. Text is drawn above the photos in layer order.

## Background generation

Enter a description of the background's colors, texture and mood. TVILY sends it to OpenRouter's image endpoint and places the generated image behind the collage photos. Leave the description blank to use the layout's plain background. Image generation requires OpenRouter credits and a compatible image model.

Set `OPENROUTER_API_KEY` and `OPENROUTER_IMAGE_MODEL` in a local `.env` file. The model must support PNG output and the requested 3:4 aspect ratio. Keep the API key private.

## Layouts

The active catalog contains 40 LICA adaptations, with eight layouts for each photo count from 2 through 6. The picker shows diagrams of photo positions and layer order. The source layout ID is stored in each template under `templates/lica/`. Earlier TVILY templates remain in their original folders.

LICA is published under CC BY 4.0. See [attribution and adaptation details](templates/lica/ATTRIBUTION.md).

## Project structure

| Path | Purpose |
| --- | --- |
| `main.go` | Starts the HTTP server and registers routes |
| `handlers/` | Uploads, layout catalog and collage rendering |
| `renderer/` | Loads geometry, crops and composites photos |
| `templates/` | Layout catalog and JSON specifications |
| `tools/import_lica.py` | Converts a local LICA layout directory into TVILY templates |
| `web/index.html` | Photo upload, layout selection and PNG preview |
| `Update.md` | Major product decisions |
| `Errors.md` | Recorded errors and resolutions |

## Regenerate LICA templates

Download the [LICA dataset](https://huggingface.co/datasets/lica-world/lica-dataset) layout specifications. With Python 3 installed, run the importer against the local `layouts` directory

```powershell
python tools/import_lica.py path/to/layouts --per-count 8
```

The importer selects distinct compositions, scales their image geometry to the TVILY canvas, and replaces the active catalog with the selected layouts. Original LICA image assets and text are not required. Review the generated layouts before publishing them.

## Existing magazine workflow

The repository retains the earlier magazine and PDF code for future work. The earlier API routes can still be used with an OpenRouter key and the `OPENROUTER_TEXT_MODEL` and `OPENROUTER_IMAGE_MODEL` settings in a local `.env` file.
