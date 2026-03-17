package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)


type HTTPServer struct {
	Addr string
}

type Config struct {
	Env string `yaml:"env" env:"ENV" env-required:"true" env_defauly:"production"`
	StoragePath string `yaml:"storage_path" env-required:"true"`
	HTTPServer `yaml:"http_server"` //structure embeddings process
}

//it is kind of constructor function - must be loaded
func MustLoad() *Config{
	var configPath string

	configPath = os.Getenv("CONFIG_PATH")

	if configPath == ""{
		flags := flag.String("config", "", "Path to the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == ""{
			log.Fatal("Connection not Established, please check the code")
		}
	}

	if _, err := os.Stat(configPath); os.IsNotExist(err){ //in the if conditon we dont need to check the condition, only getting the error, this is why we used underscore just after the if _ , it is kind of GO technique
		log.Fatalf("Config file does not exist: %s", configPath)
	}

	var cfg Config

	err := cleanenv.ReadConfig(configPath, &cfg)

	if err != nil {
		log.Fatalf("Can not read config file: %s", err.Error())
	}

	return &cfg  //returning the pointer of the config we used *Config
}