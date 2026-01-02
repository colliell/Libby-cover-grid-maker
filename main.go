package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image/jpeg"
	"io"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	gim "github.com/ozankasikci/go-image-merge"
)

func main() {
	fmt.Println("Starting...")
	// Command-line arg for filename, default libbytag.json
	filename := flag.String("filename", "libbytag.json", "JSON exported tag filename")
	del := flag.Bool("delete", false, "Use this flag to delete all downloaded cover images")
	flag.Parse()

	// Proces libbytag JSON file
	if !strings.HasSuffix(*filename, ".json") {
		fmt.Println(fmt.Sprintf("File %s is not a json file, exiting", *filename))
		os.Exit(1)
	}
	jsonFile, err := os.Open(*filename)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error opening %s, exiting: %s", *filename, err.Error()))
		os.Exit(1)
	}
	fmt.Println("Successfully opened: " + *filename)
	defer jsonFile.Close()
	byteValue, err := os.ReadFile(*filename)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error reading %s: %s", *filename, err.Error()))
		os.Exit(1)
	}

	var result map[string]any
	json.Unmarshal([]byte(byteValue), &result)

	var urls []string

	// Get all of the cover URLs
	for r := range result {
		if r == "titles" {
			t := result[r].([]any)
			for _, i := range t {
				j := i.(map[string]any)
				for k, v := range j {
					if k == "cover" {
						cover := v.(map[string]any)
						url := cover["url"].(string)
						urls = append(urls, url)
					}
				}
			}
		}
	}
	fmt.Println(fmt.Sprintf("Processed %d covers", len(urls)))

	gridImages := []*gim.Grid{}
	for i, url := range urls { // download all of the cover URLs
		coverFile := fmt.Sprintf("download-%d.jpeg", i+1)
		err = DownloadFile(url, coverFile)
		if err != nil {
			fmt.Println(fmt.Sprintf("Error downloading %s: %s", url, err.Error()))
		} else {
			// Include downloaded cover URL in image
			image := gim.Grid{ImageFilePath: coverFile}
			gridImages = append(gridImages, &image)
		}
	}
	// Create grid of all covers
	rows, cols := GetGridSize(len(gridImages)) // get ideal number of grid columns and rows
	rgba, err := gim.New(gridImages, cols, rows).Merge()
	if err != nil {
		fmt.Println(fmt.Sprintf("Error merging covers into grid, exiting: %s", err.Error()))
		os.Exit(1)
	}
	gridFilename := fmt.Sprintf("grid-%d.jpeg", time.Now().Unix())
	file, err := os.Create(gridFilename)
	if err != nil {
		fmt.Println(fmt.Sprintf("Error creating final grid file %s, exiting: %s", gridFilename, err.Error()))
		os.Exit(1)
	}
	err = jpeg.Encode(file, rgba, &jpeg.Options{Quality: 80})
	if err != nil {
		fmt.Println(fmt.Sprintf("Error encoding final grid into %s, exiting: %s", file.Name(), err.Error()))
		os.Exit(1)
	}

	fmt.Println("Successfully created grid of cover images: " + gridFilename)
	if *del {
		numDeletedImages := 0
		for _, g := range gridImages {
			err = os.Remove(g.ImageFilePath)
			if err != nil {
				fmt.Println(fmt.Sprintf("Error deleting file %s: %s", g.ImageFilePath, err.Error()))
			} else {
				numDeletedImages++
			}
		}
		fmt.Println(fmt.Sprintf("Deleted %d images", numDeletedImages))
	}
	fmt.Println("...done")
}

// DownloadFile downloads url to a local file path
func DownloadFile(url, filepath string) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	out, err := os.Create(filepath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return err
}

// GetGridSize returns number of rows and columns for near-square grid
func GetGridSize(n int) (rows, cols int) {
	if n <= 0 {
		return 0, 0
	}

	cols = int(math.Ceil(math.Sqrt(float64(n))))
	rows = int(math.Ceil(float64(n) / float64(cols)))
	return
}
