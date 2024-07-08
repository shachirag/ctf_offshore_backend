package app

import (
	"ctfOffShore/config"
	"ctfOffShore/database"
)

func SetupAndRunApp() error {
	err := config.LoadENV()
	if err != nil {
		return err
	}

	err = database.SetupAWSClient()
	if err != nil {
		return err
	}

	return nil
}
