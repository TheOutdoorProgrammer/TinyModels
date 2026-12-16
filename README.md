# TinyModels

This is my NO AI project. Just kidding, I still use AI but it doesnt write much of the code. Look at the rules in AGENTS.md. Essentially the agent can guide me (and help with hard math problems) but 98% of this codebase was written the good old fashion way. With tears and trial and error.

I want to use this project for two things. First, to keep my golang skills sharp. Second, to understand the innerworkings of how AI models actually work.

Clone the project and give it a try!

```bash
git clone git@github.com:TheOutdoorProgrammer/TinyModels.git

go run ./cmd/tinymodels train --model counts
```

You can see the current counts model parameters in [its model.json file](./models/counts/model.json)

# Models

## Counts
This model can count up however many numbers you want from some starting number.

# Learning

## Learned

- Training, I have the basics of how training works fundamentally.

## What I want to learn

- Layers
- Backpropagation
- Attention
- Optimizer
- Gradients
- Tokenization
- Portable Model Graphs
- Loss
- Context and Generation
- Quantization and storage
- Generalization
- Model Architecture and runtime