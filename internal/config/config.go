
package config


import "os"
import "path/filepath"
import "encoding/json"

const configFileName string = ".gatorconfig.json"







type Config struct {

	DBURL string `json:"db_url"`
	CurrentUserName string `json:"current_user_name"`


}







func getConfigPath() (string, error) {

	locate , eroare0:= os.UserHomeDir()

	if eroare0 != nil {
		return "" , eroare0
	}

	fullPath := filepath.Join(locate, configFileName)

	return fullPath, nil
}







func Read()(Config, error) {

	path, eroare0 := getConfigPath()

	if eroare0 != nil {
		return Config{} , eroare0
	}

	byteArray , eroare1 := os.ReadFile(path)

	if eroare1 != nil {
		return Config{}, eroare1
	}

	var cfg Config

	eroare2 := json.Unmarshal(byteArray, &cfg)

	if eroare2 != nil {
		return Config{}, eroare2
	}

	return cfg , nil



}




func write (cfg Config) error {

	data , eroare0 := json.Marshal(cfg)
	if eroare0 != nil {
		return eroare0
	}


	path , eroare1 := getConfigPath()
	if eroare1 != nil {
		return eroare1
	}


	eroare2 := os.WriteFile(path, data , 0600)
	if eroare2 != nil {
		return eroare2
	}

	return eroare2

}





func(c *Config) SetUser(username string ) error {

	c.CurrentUserName = username

	eroare := write(*c)

	if eroare != nil {
    	return eroare
	}

	return nil

}


































