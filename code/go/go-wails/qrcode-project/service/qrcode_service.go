package service

import (
	"net/http"
	"strconv"

	"github.com/skip2/go-qrcode"
)

// QRService handles QR code generation
type QRService struct {
	// We can add state here if needed
}

// NewQRService creates a new QR service
func NewQRService() *QRService {
	return &QRService{}
}

// Generate creates a QR code from the given text
func (s *QRService) Generate(text string, size int) ([]byte, error) {
	// Generate the QR code
	qr, err := qrcode.New(text, qrcode.Medium)
	if err != nil {
		return nil, err
	}

	// Convert to PNG
	png, err := qr.PNG(size)
	if err != nil {
		return nil, err
	}

	return png, nil
}

func (s *QRService) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract the text parameter from the request
	text := r.URL.Query().Get("text")
	if text == "" {
		http.Error(w, "Missing 'text' parameter", http.StatusBadRequest)
		return
	}
	// Extract Size parameter from the request
	sizeText := r.URL.Query().Get("size")
	if sizeText == "" {
		sizeText = "256"
	}
	size, err := strconv.Atoi(sizeText)
	if err != nil {
		http.Error(w, "Invalid 'size' parameter", http.StatusBadRequest)
		return
	}

	// Generate the QR code
	qrCodeData, err := s.Generate(text, size)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Write the QR code data to the response
	w.Header().Set("Content-Type", "image/png")
	w.Write(qrCodeData)
}
