package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"strconv"
)

func startServer() {
	mux := http.NewServeMux()

	// CORS middleware
	cors := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	}

	mux.HandleFunc("/api/test", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Image to Sound backend is running!")
	})

	mux.HandleFunc("/api/encode", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "POST method required", http.StatusMethodNotAllowed)
			return
		}

		err := r.ParseMultipartForm(10 << 20)
		if err != nil {
			http.Error(w, "Error reading uploaded image", http.StatusBadRequest)
			return
		}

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

		matrix := imageToMatrix(img)

		fmt.Println("Matrix created successfully!")

		durationInSeconds := columnDuration / 1000

		audio := testsample(matrix, minFrequency, maxFrequency, durationInSeconds)

		fmt.Println("Audio generated successfully!")

		w.Header().Set("Content-Type", "audio/wav")
		w.Header().Set("Content-Disposition", "inline; filename=image.wav")

		w.Write(audio)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server running on port:", port)

	err := http.ListenAndServe("0.0.0.0:"+port, cors(mux))
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
