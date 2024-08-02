package google

import (
	"context"
	"ctfOffShore/graph/model"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/vektah/gqlparser/v2/gqlerror"
)

type GeocodingResponse struct {
	Results []struct {
		AddressComponents []AddressComponent `json:"address_components"`
	} `json:"results"`
}

func GetLocationByLatLng(ctx context.Context, input model.LocationInput) (*model.PlaceDetails, error) {

	apiKey := os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/geocode/json?latlng=%f,%f&key=%s", input.Lat, input.Lng, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return nil, gqlerror.Errorf("error calling Google Geocoding API")
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, gqlerror.Errorf("error in API response")
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, gqlerror.Errorf("error reading API response")
	}

	var prettyBody interface{}
	if err := json.Unmarshal(body, &prettyBody); err != nil {
		return nil, gqlerror.Errorf("error unmarshalling API response")
	}

	prettyBodyJSON, err := json.MarshalIndent(prettyBody, "", "  ")
	if err != nil {
		return nil, gqlerror.Errorf("error marshalling API response")
	}

	fmt.Println("body", string(prettyBodyJSON))

	var errorResp struct {
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.ErrorMessage != "" {
		return nil, gqlerror.Errorf(errorResp.ErrorMessage)
	}

	var apiResp GeocodingResponse
	err = json.Unmarshal(body, &apiResp)
	if err != nil {
		return nil, gqlerror.Errorf("error parsing API response")
	}

	placeDetails := model.PlaceDetails{
		Latitude:  input.Lat,
		Longitude: input.Lng,
	}

	for _, component := range apiResp.Results[0].AddressComponents {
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
