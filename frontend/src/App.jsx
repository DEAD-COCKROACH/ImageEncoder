
import { useState, useRef, useEffect } from 'react'
import './App.css'

function App() {
  const [image, setImage] = useState(null)
  const [preview, setPreview] = useState(null)
  const [audioURL, setAudioURL] = useState(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)
  const [playing, setPlaying] = useState(false)

  const [minFrequency, setMinFrequency] = useState('300')
  const [maxFrequency, setMaxFrequency] = useState('8000')
  const [columnDuration, setColumnDuration] = useState('50')

  const audioRef = useRef(null)

  useEffect(() => {
    return () => {
      if (preview) URL.revokeObjectURL(preview)
      if (audioURL) URL.revokeObjectURL(audioURL)
    }
  }, [preview, audioURL])

  function handleImageUpload(event) {
    const file = event.target.files[0]
    if (!file) return

    setImage(file)
    setPreview(URL.createObjectURL(file))
    setAudioURL(null)
    setError(null)
    setPlaying(false)
  }

  async function handleGenerateAudio() {
    if (!image) {
      setError('Please upload an image first')
      return
    }

    const min = Number(minFrequency)
    const max = Number(maxFrequency)
    const duration = Number(columnDuration)

    if (
      minFrequency === '' ||
      maxFrequency === '' ||
      columnDuration === ''
    ) {
      setError('Please fill in all configuration fields')
      return
    }

    if (!Number.isFinite(min) || !Number.isFinite(max) || min < 0 || max <= min) {
      setError('Minimum frequency must be non-negative and lower than maximum frequency')
      return
    }

    if (!Number.isFinite(duration) || duration < 10 || duration > 200) {
      setError('Column duration must be between 10 and 200 ms')
      return
    }

    setLoading(true)
    setError(null)
    setPlaying(false)
    setAudioURL(null)

    if (audioRef.current) {
      audioRef.current.pause()
    }

    const formData = new FormData()
    formData.append('image', image)
    formData.append('minFrequency', minFrequency)
    formData.append('maxFrequency', maxFrequency)
    formData.append('columnDuration', columnDuration)

    try {
      const response = await fetch('https://imageencoder.onrender.com/api/encode', {
        method: 'POST',
        body: formData,
      })

      if (!response.ok) {
        throw new Error(await response.text())
      }

      const audioBlob = await response.blob()
      const url = URL.createObjectURL(audioBlob)
      setAudioURL(url)
    } catch (err) {
      setError(err.message || 'Failed to generate audio')
    } finally {
      setLoading(false)
    }
  }

  async function handlePlay() {
    if (!audioRef.current || !audioURL) return

    if (playing) {
      audioRef.current.pause()
      setPlaying(false)
    } else {
      try {
        await audioRef.current.play()
        setPlaying(true)
      } catch {
        setError('Unable to play audio')
      }
    }
  }

  function handleDownload() {
    if (!audioURL) return

    const link = document.createElement('a')
    link.href = audioURL
    link.download = 'image.wav'
    link.click()
  }

  function handleRemoveImage() {
    setImage(null)
    setPreview(null)
    setAudioURL(null)
    setError(null)
    setPlaying(false)
  }

  return (
    <main className="app">
      <h1>IMAGE TO SOUND ENCODER</h1>

      <div className="workspace">
        <section className="input-section">
          <h2>INPUT</h2>

          <label className="upload-box">
            {preview ? (
              <img src={preview} alt="Preview" className="preview-image" />
            ) : (
              <div className="upload-placeholder">
                <span className="upload-icon">↑</span>
                <p>Choose image</p>
                <small>PNG · JPG · WEBP</small>
              </div>
            )}

            <input
              type="file"
              accept="image/png,image/jpeg,image/webp"
              hidden
              onChange={handleImageUpload}
            />
          </label>

          {image && (
            <div className="file-name">
              {image.name}
              <button onClick={handleRemoveImage}>×</button>
            </div>
          )}
        </section>

        <section className="config-section">
          <h2>CONFIGURATION</h2>

          <div className="config-item">
            <span>Minimum frequency (Hz)</span>
            <input
              type="number"
              value={minFrequency}
              onChange={(e) => setMinFrequency(e.target.value)}
            />
          </div>

          <div className="config-item">
            <span>Maximum frequency (Hz)</span>
            <input
              type="number"
              value={maxFrequency}
              onChange={(e) => setMaxFrequency(e.target.value)}
            />
          </div>

          <div className="config-item">
            <span>Column duration (ms)</span>
            <input
              type="number"
              min="10"
              max="200"
              value={columnDuration}
              onChange={(e) => setColumnDuration(e.target.value)}
            />
          </div>
        </section>
      </div>

      <section className="audio-section">
        <h2>AUDIO</h2>

        <button
          className="download-button generate-button"
          disabled={!image || loading}
          onClick={handleGenerateAudio}
        >
          {loading ? 'GENERATING AUDIO...' : 'GENERATE AUDIO'}
        </button>

        <div className="audio-controls">
          <button
            className="play-button"
            disabled={!audioURL || loading}
            onClick={handlePlay}
          >
            {playing ? '❚❚' : '▶'}
          </button>

          <div className="audio-track">
            <span>
              {loading
                ? 'Generating audio...'
                : error
                  ? error
                  : audioURL
                    ? 'Audio generated successfully'
                    : 'Audio not generated'}
            </span>
          </div>
        </div>

        <audio
          ref={audioRef}
          src={audioURL || undefined}
          onEnded={() => setPlaying(false)}
          onPause={() => setPlaying(false)}
        />

        <button
          className="download-button"
          disabled={!audioURL || loading}
          onClick={handleDownload}
        >
          DOWNLOAD AUDIO
        </button>
      </section>
    </main>
  )
}

export default App
