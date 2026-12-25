# Model tools

Let your AI call the image and classifier models from providers you are **already signed in to** — generate or edit images, or ask structured choice, score, and yes/no questions with confidence scores.

![Model tools](./diagram.svg)

## Try asking the AI

- **Check available models**: "List the image and classifier models I'm currently signed in to."
- **Generate or edit an image**: "Use an available image model to draw a clean 16:9 workspace illustration as a new file."
- **Classify with confidence**: "Use a classifier model to label this feedback as bug, feature request, or question and share the confidence."

Every generated image is saved locally as a brand-new file (never overwriting existing ones), shown as a clickable thumbnail in chat, and visible to the model too.

<details>
<summary>Tools, parameters & limits</summary>

| Tool              | Purpose                                                            | Key parameters                                                                           | Limits & timeout                                                                              |
| ----------------- | ------------------------------------------------------------------ | ---------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `model_list`      | List signed-in image or classifier models grouped by provider      | `type` (`image` / `classifier`), optional `query`                                        | Takes no custom API key or endpoint URL                                                       |
| `generate_images` | Generate images or edit from reference images                      | `provider`, `model`, `prompt`, optional `referenceImages`, `aspectRatio`, `size`, `name` | Up to **8** ref images, **20 MB** each (absolute local PNG/JPEG/GIF/WebP); **10 min** timeout |
| `classify`        | Answer structured questions about a JSON `state` + optional images | `provider`, `model`, `state`, `questions`, optional `images`                             | Up to **8** images, **20 MB** each (only for models with `image` input); **2 min** timeout    |

- **Classifier question types**:
  - `choice` (at least 2 labeled meanings): returns `choice`, `probabilities`, and `confidence`;
  - `score` (at least 2 levels, lowest first): returns expected `score` and `confidence`;
  - `bool` (`true`/`false` meanings): returns `probability` of `true`.
- **Never overwrites files**: `generate_images` saves to `generated-images/<stem>-<8-char-id>.<ext>` using exclusive creation (`wx`) and returns a resized preview block so the model doesn't need to re-read it.

</details>

<details>
<summary>Safety guardrails, permissions, billing & disabling</summary>

| Session type      | `model_list` | `classify` | `generate_images` |
| ----------------- | ------------ | ---------- | ----------------- |
| Write session     | Allowed      | Allowed    | Allowed           |
| Read-only session | Allowed      | Allowed    | **Blocked**       |

- **Signed-in providers only**: calls use only credentials already configured in Piggy — no external API keys or custom endpoints are accepted.
- **Image validation**: `referenceImages` and `images` require existing absolute local paths whose detected MIME type is PNG, JPEG, GIF, or WebP.
- **Billing & latency**: both `generate_images` and `classify` are billed at your provider's prices. Image generation can take minutes; `stopReason` reports errors or aborts explicitly.
- **Turning it off**: disabling removes only the 3 tools; generated images on disk and past chat messages stay intact.

</details>

<details>
<summary>Execution flow</summary>

```mermaid
flowchart LR
  A["AI Tool Call"] --> G["Gateway model_tools"]
  G --> L["model_list (signed-in only)"]
  G --> I["generate_images (new file via wx)"]
  G --> C["classify (probs & confidence)"]
  I --> V["Return path + resized preview"]
```

</details>
