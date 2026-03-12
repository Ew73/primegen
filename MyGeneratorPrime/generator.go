package main

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/jung-kurt/gofpdf"
)

func generatePDF(name, prime, imgPath string) {

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	pdf.Image("wantedVierge.jpg", 0, 0, 210, 297, false, "", 0, "")

	pdf.Image(imgPath, 40, 75, 130, 90, false, "", 0, "")

	pdf.SetFont("Arial", "B", 80)
	pdf.SetTextColor(60, 40, 20)
	pdf.SetXY(0, 219)
	pdf.CellFormat(210, 10, name, "", 0, "C", false, 0, "")

	pdf.ImageOptions(
		imgPath,
		20,
		63,
		170,
		125,
		false,
		gofpdf.ImageOptions{
			ImageType: "",
			ReadDpi:   true,
		},
		0,
		"",
	)

	pdf.SetFont("Arial", "B", 55)
	pdf.SetXY(0, 250)
	pdf.CellFormat(210, 10, prime, "", 0, "C", false, 0, "")

	fileName := name + "_wanted.pdf"
	err := pdf.OutputFileAndClose(fileName)
	if err != nil {
		fmt.Println("Error creating PDF:", err)
		return
	}

	fmt.Println("Generated:", fileName)
}

func processCSV(path string) {

	file, err := os.Open(path)
	if err != nil {
		fmt.Println("Error opening CSV:", err)
		return
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = ';'

	records, err := reader.ReadAll()
	if err != nil {
		fmt.Println("Error reading CSV:", err)
		return
	}

	for _, record := range records {

		if len(record) < 3 {
			continue
		}

		name := record[0]
		prime := record[1]
		img := record[2]

		generatePDF(name, prime, img)
	}
}
