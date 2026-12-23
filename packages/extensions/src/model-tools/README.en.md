# Model tools

Lets the model call the image and classifier models you are signed in to: draw, edit a picture, or judge some content.

![Model tools](./diagram.svg)

- **Only providers you signed in to**: `model_list` shows what is available; the tools take no other key or address
- **Images stay on this computer**: `generate_images` saves each one as a new file and never overwrites; click a thumbnail to enlarge it, and the model sees it too
- **Answers say how sure they are**: `classify` handles choices, scores and yes/no questions, with probabilities or confidence
- **No images from read-only sessions**: they only get `model_list` and `classify`

Generating and classifying are billed at your provider's prices.
