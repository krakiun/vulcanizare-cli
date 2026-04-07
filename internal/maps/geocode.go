package maps

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type GeocodeResult struct {
	FormattedAddress string
	Lat              float64
	Lng              float64
}

type geocodeResponse struct {
	Status  string `json:"status"`
	Results []struct {
		FormattedAddress string `json:"formatted_address"`
		Geometry         struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
}

func Geocode(address, apiKey string) (*GeocodeResult, error) {
	endpoint := "https://maps.googleapis.com/maps/api/geocode/json"
	params := url.Values{}
	params.Set("address", address)
	params.Set("region", "ro")
	params.Set("key", apiKey)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(endpoint + "?" + params.Encode())
	if err != nil {
		return nil, fmt.Errorf("eroare geocodare: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var gr geocodeResponse
	if err := json.Unmarshal(body, &gr); err != nil {
		return nil, fmt.Errorf("raspuns invalid Google Maps")
	}

	if gr.Status != "OK" || len(gr.Results) == 0 {
		return nil, fmt.Errorf("adresa negasita pe Google Maps (status: %s)", gr.Status)
	}

	r := gr.Results[0]
	return &GeocodeResult{
		FormattedAddress: r.FormattedAddress,
		Lat:              r.Geometry.Location.Lat,
		Lng:              r.Geometry.Location.Lng,
	}, nil
}
