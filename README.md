# Godjian

A modern desktop chat application built with Go and Vue.js.

## Features

- Multi-provider support (OpenAI, Claude, Gemini)
- Custom API endpoint configuration
- Local message persistence
- Markdown rendering
- Dark theme UI

## Tech Stack

- **Backend**: Go (Wails v2)
- **Frontend**: Vue 3 + TypeScript + Element Plus
- **Database**: SQLite

## Build from Source

```bash
# Install dependencies
cd frontend && npm install && cd ..

# Build
wails build -platform windows/amd64
```

## Usage

1. Download the latest release
2. Run `godjian.exe`
3. Add your API provider and start chatting

## Configuration

- **Provider**: Select your API provider (OpenAI / Claude / Gemini)
- **Base URL**: Custom API endpoint (supports proxy/middleware)
- **API Key**: Your API authentication key
- **Model**: Specify the model to use

## License

MIT
