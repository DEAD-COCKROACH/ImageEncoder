# ImageEncoder

**Image-to-Sound Encoder** — Convert images into audio using brightness-based sound encoding.

ImageEncoder is a web application that transforms an image into sound. It converts the image into a pixel-based brightness matrix and uses that data to generate audio, allowing visual information to be represented and experienced through sound.

## Features

- Upload images and convert them into audio.
- Convert image brightness into sound frequencies.
- Configure minimum and maximum frequency ranges.
- Adjust the duration of each image column to control audio length.
- Generate audio directly in the browser for playback.
- Download the generated audio as a WAV file.

## How It Works

1. **Image Processing** — The uploaded image is decoded and processed by the Go backend.
2. **Brightness Mapping** — Pixel brightness is converted into a numerical matrix.
3. **Sound Generation** — Image data is mapped to audio frequencies using the configured frequency range.
4. **Audio Output** — The generated audio is returned to the frontend for playback or download.

The image is represented through sound by translating its visual pixel information into audio signals.

## Tech Stack

| Component | Technology |
|---|---|
| Backend | Go |
| Frontend | React |
| Development Server | Vite |
| Audio Format | WAV |

## Configuration

| Parameter | Description |
|---|---|
| Minimum Frequency | Lower bound of the generated frequency range |
| Maximum Frequency | Upper bound of the generated frequency range |
| Column Duration | Controls how long each image column contributes to the audio |

## Running Locally

### Prerequisites

- [Go](https://go.dev/dl/)
- [Node.js](https://nodejs.org/)

### 1. Clone the repository

```bash
git clone https://github.com/YOUR_USERNAME/ImageEncoder.git
cd ImageEncoder
```

### 2. Start the backend

```bash
cd backend
go run .
```

### 3. Start the frontend

Open a new terminal:

```bash
cd frontend
npm install
npm run dev
```

Open the local URL provided by Vite in your browser.

## Project Structure

```text
ImageEncoder/
├── backend/
│   ├── main.go
│   ├── server.go
│   ├── audiogen.go
│   └── go.mod
│
├── frontend/
│   ├── src/
│   ├── public/
│   ├── package.json
│   └── vite.config.js
│
└── .gitignore
```

## Purpose

This project explores the relationship between image processing and sound generation, experimenting with how visual data can be transformed into an auditory representation.

---

Developed as a personal project using Go and React.
