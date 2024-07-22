package entity

type MiscEntity struct {
	Id     string   `json:"id" bson:"_id"`
	States []string `json:"states" bson:"states"`
}
