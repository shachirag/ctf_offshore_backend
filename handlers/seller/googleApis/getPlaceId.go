package google

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"

	"ctfOffShore/graph/model"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

type Prediction struct {
	Description string `json:"description"`
	PlaceID     string `json:"place_id"`
}

type AutocompleteResponse struct {
	Predictions []Prediction `json:"predictions"`
}

func GetPlaceId(ctx context.Context, input string) ([]*model.Prediction, error) {
	if input == "" {
		return nil, gqlerror.Errorf("input field is required")
	}

	// Remove spaces from the input
	input = strings.ReplaceAll(input, " ", "")

	apiKey := os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/place/autocomplete/json?types=locality|administrative_area_level_1|country|postal_code&input=%s&key=%s", input, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return nil, gqlerror.Errorf("error calling google place api")
	}
	defer response.Body.Close()

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, gqlerror.Errorf("error reading api response")
	}

	var autocompleteResp AutocompleteResponse
	err = json.Unmarshal(body, &autocompleteResp)
	if err != nil {
		return nil, gqlerror.Errorf("error parsing api response")
	}

	var predictions []*model.Prediction
	for _, pred := range autocompleteResp.Predictions {
		predictions = append(predictions, &model.Prediction{
			Description: pred.Description,
			PlaceID:     pred.PlaceID,
		})
	}

	return predictions, nil
}
