package service

import (
	"fmt"
	"net/http"
	"net/url"
	"math"
	"io/ioutil"
	"encoding/json"
	"abshar-test/config"
)

var mapConfig = config.LoadMapConfig()

type DistanceMatrixResponse struct {
	Distance []struct {
		OriginIndex      string  `json:"origin_index"`
		DestinationIndex string  `json:"destination_index"`
		Distance         float64 `json:"distance"`
	} `json:"distance"`
}


func CalculateDistanceCost(lat1, lng1, lat2, lng2 float64) (int, error) {
	origins := fmt.Sprintf("o1,%f,%f", lat1, lng1)
	destinations := fmt.Sprintf("d1,%f,%f", lat2, lng2)

	filter := url.QueryEscape("type eq distance")

	url := fmt.Sprintf("%s/distancematrix?origins=%s&destinations=%s&$filter=%s",
		mapConfig.BaseURL, origins, destinations, filter)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("x-api-key", mapConfig.APIKey)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return 0, err
	}



	var data DistanceMatrixResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return 0, err
	}

	if len(data.Distance) == 0 {
		return 0, fmt.Errorf("no distance data returned")
	}

	priceUnits := math.Ceil(data.Distance[0].Distance / 100)
	cost := int(priceUnits) * mapConfig.PricePer100Meters

	return cost, nil
}



