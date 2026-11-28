package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"strconv"
)

func startServer() {
	http.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Image to Sound backend is running!")
	})

	http.HandleFunc("/api/encode", func(w http.ResponseWriter, r *http.Request) {

		// CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "POST method required", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, "Error reading uploaded image", http.StatusBadRequest)
			return
		}

		// Read configuration values
		minFrequency, err := strconv.ParseFloat(r.FormValue("minFrequency"), 64)
		if err != nil {
			http.Error(w, "Invalid minimum frequency", http.StatusBadRequest)
			return
		}

		maxFrequency, err := strconv.ParseFloat(r.FormValue("maxFrequency"), 64)
		if err != nil {
			http.Error(w, "Invalid maximum frequency", http.StatusBadRequest)
			return
		}

		columnDuration, err := strconv.ParseFloat(r.FormValue("columnDuration"), 64)
		if err != nil {
			http.Error(w, "Invalid column duration", http.StatusBadRequest)
			return
		}

		if columnDuration < 10 || columnDuration > 200 {
			http.Error(w, "Column duration must be between 10 and 200 ms", http.StatusBadRequest)
			return
		}

		if minFrequency >= maxFrequency {
			http.Error(w, "Minimum frequency must be lower than maximum frequency", http.StatusBadRequest)
			return
		}

		file, _, err := r.FormFile("image")
		if err != nil {
			http.Error(w, "No image uploaded", http.StatusBadRequest)
			return
		}
		defer file.Close()

		img, format, err := image.Decode(file)
		if err != nil {
			http.Error(w, "Invalid image file", http.StatusBadRequest)
			return
		}

		fmt.Println("Image received successfully!")
		fmt.Println("Format:", format)
		fmt.Println("Width:", img.Bounds().Dx())
		fmt.Println("Height:", img.Bounds().Dy())

		// Convert image into brightness matrix
		matrix := imageToMatrix(img)

		fmt.Println("Matrix created successfully!")

		// Convert column duration from milliseconds to seconds
		durationInSeconds := columnDuration / 1000

		// Generate audio using the user configuration
		audio := testsample(matrix, minFrequency, maxFrequency, durationInSeconds)

		fmt.Println("Audio generated successfully!")

		// Send WAV audio back to the client
		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Content-Disposition", "inline; filename=image.wav")

		w.Write(audio)
	})

	fmt.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
