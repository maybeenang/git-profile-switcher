package config

import (
	"fmt"
	"os"

	"github.com/maybeenang/git-profile-switcher/internal/git"
	"github.com/spf13/viper"
)

type Profile struct {
	Name  string `mapstructure:"name"`
	Email string `mapstructure:"email"`
}

type Config struct {
	Profiles map[string]Profile `mapstructure:"profiles"`
}

// initiliwze config
func Init() {
	// get home directory
	home, err := os.UserHomeDir()

	if err != nil {
		fmt.Println("Error getting home directory:", err)
		os.Exit(1)
	}

	viper.AddConfigPath(home)
	viper.SetConfigType("yaml")
	viper.SetConfigName(".git-profile-switcher")

	// try to read config
	if err := viper.ReadInConfig(); err != nil {

		// check if error is because config file not found
		_, ok := err.(viper.ConfigFileNotFoundError)
		if ok {
			// create default config file
			createDefaultConfig()
			return
		}

		fmt.Println("Error reading config file:", err)
	}
}

func GetProfile(key string) (*Profile, error) {
	var config Config

	err := viper.Unmarshal(&config)
	if err != nil {
		return &Profile{}, err
	}

	profile, exists := config.Profiles[key]
	if !exists {
		return nil, fmt.Errorf("profile %s not found", key)
	}

	return &profile, nil
}

func createDefaultConfig() {

	fmt.Println("Info: No config file found. creating default config file at ~/.git-profile-switcher.yaml")

	// get default git identity
	name, email, err := git.GetGlobalIdentity()

	if name == "" || email == "" || err != nil {
		fmt.Println("Info: No global git profile found. config file will be created without default profile.")
	}

	defaultProfile := Profile{
		Name:  name,
		Email: email,
	}

	viper.Set("profiles.default", defaultProfile)

	if err := viper.SafeWriteConfig(); err != nil {
		fmt.Println("Error creating default config file:", err)
		return
	}
}
