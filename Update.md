# TVILY Project Decisions and Updates

This is a short record of major product and architecture decisions. It is not intended to mirror every code edit.

## Product direction

- **Current focus: photo collage generation.** Prioritize uploading photos, selecting compositions, and rendering collages with good photo placement and backgrounds.
- Magazine features such as trip context, generated writing, and magazine page workflows are deferred until later.
- TVILY's existing magazine PDF workflow remains part of the project history; the focus change sets the priority for upcoming work.
- A user may repeat layouts across pages. Layouts are selected from the local template catalog and shown in increasing photo-count order.
- AI-driven layout planning is a possible future direction.

## Rendering and templates

- Templates are grouped into family subfolders and define deterministic photo composition geometry.
- Photos fill their target slots using a centered crop that preserves their aspect ratio. The canvas may have a background.
- The active catalog uses 40 adapted LICA compositions, balanced across 2–6 photos. The original TVILY templates remain in the repository. LICA attribution and conversion details are in `templates/lica/ATTRIBUTION.md`.
- Page layouts reserve space for writing. Templates may define text areas; otherwise TVILY calculates a bottom writing area based on photo count and passes its character limit to the text model.
- The renderer combines the selected template, uploaded photos, generated page background, and optional page writing, then exports pages as a PDF.

## AI boundaries and providers

- The collage flow accepts a background description and uses the OpenRouter image model to generate a background behind the uploaded photos. An empty description uses the layout's plain background.
- Photo analysis and AI layout planning were removed from the active pipeline. The current layout choice is made by the user/local template selection, not by a model.
- Text generation is a separate step after layout selection. The OpenRouter text model receives the trip context, chosen style (poem, prose, or quote), and each page's layout/text-area limits. It does not inspect uploaded photos.
- OpenRouter image generation is used for page backgrounds. Text and image tasks use separate model settings.
- Hugging Face and Gemini were explored, but account credits/free-tier limits blocked continued use. OpenRouter is the current provider path.
- API credentials stay in local environment configuration and must never be committed or copied into project notes.

## Reliability decisions

- Generated page writing is validated for page order, non-empty text, and the character limits of the selected layouts before rendering.
- Users can review and edit the generated writing before the final PDF is built.
- OpenRouter text requests do not disable reasoning because the selected endpoint requires it. The completion budget was increased to leave room for both reasoning and visible page copy.
- Background image model aspect-ratio support must match the canvas ratio requested by the renderer.

## MCP exploration

- MCP is being considered as an optional way to expose TVILY operations to AI assistants. It is not currently part of the website's core generation path and does not replace direct backend model calls.
