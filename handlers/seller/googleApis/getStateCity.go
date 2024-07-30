package google

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"ctfOffShore/graph/model"

	"github.com/vektah/gqlparser/v2/gqlerror"
)

type AddressComponent struct {
	LongName  string   `json:"long_name"`
	ShortName string   `json:"short_name"`
	Types     []string `json:"types"`
}

// type ApiResponse struct {
// 	Status  bool   `json:"status"`
// 	Message string `json:"message"`
// 	Data    struct {
// 		Country     string  `json:"country"`
// 		CountryCode string  `json:"countryCode"`
// 		State       string  `json:"state"`
// 		PinCode     string  `json:"pinCode"`
// 		City        string  `json:"city"`
// 		Latitude    float64 `json:"latitude"`
// 		Longitude   float64 `json:"longitude"`
// 	} `json:"data"`
// }

type PlaceDetailsResponse struct {
	AddressComponents []AddressComponent `json:"address_components"`
	Geometry          struct {
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"geometry"`
}

type ApiResponse struct {
	Result PlaceDetailsResponse `json:"result"`
}

func GetPlaceDetails(ctx context.Context, placeId string) (*model.PlaceDetails, error) {
	if placeId == "" {
		return nil, gqlerror.Errorf("place_id parameter is required")
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/place/details/json?fields=address_components,geometry&place_id=%s&key=%s", placeId, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return nil, gqlerror.Errorf("error calling Google Place Details API")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, gqlerror.Errorf("Invalid place_id or error in API response")
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, gqlerror.Errorf("error reading API response")
	}

	var errorResp struct {
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.ErrorMessage != "" {
		return nil, gqlerror.Errorf(errorResp.ErrorMessage)
	}

	var apiResp ApiResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		return nil, gqlerror.Errorf("error parsing API response")
	}

	placeDetails := model.PlaceDetails{
		Latitude:  apiResp.Result.Geometry.Location.Lat,
		Longitude: apiResp.Result.Geometry.Location.Lng,
	}

	for _, component := range apiResp.Result.AddressComponents {
		if contains(component.Types, "country") {
			placeDetails.Country = component.LongName
			placeDetails.CountryCode = component.ShortName
		} else if contains(component.Types, "locality") {
			placeDetails.City = component.LongName
		} else if contains(component.Types, "administrative_area_level_1") {
			placeDetails.State = component.LongName
		} else if contains(component.Types, "postal_code") {
			placeDetails.PinCode = component.LongName
		}
	}

	return &placeDetails, nil
}

func contains(slice []string, target string) bool {
	for _, item := range slice {
		if item == target {
			return true
		}
	}
	return false
}
