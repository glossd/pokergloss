package goconf

import (
	"encoding/json"
	"fmt"
	log "github.com/sirupsen/logrus"
	"io"
	"os"
)

func loadSecretsIntoConfig() {
	secretEnvs, err := loadSecrets()
	if err != nil {
		log.Printf("loadSecretsIntoConfig error: %v", err)
		return
	}
	gcpCreds := secretEnvs["PG_GCP_CREDENTIALS"]
	if gcpCreds != "" {
		Props.GCP.Credentials = gcpCreds
	}

	dbUsername := secretEnvs["PG_DB_USERNAME"]
	if dbUsername != "" {
		Props.DB.Username = dbUsername
	}

	dbPassword := secretEnvs["PG_DB_PASSWORD"]
	if dbPassword != "" {
		Props.DB.Password = dbPassword
	}

	mailUsername := secretEnvs["PG_MAIL_USERNAME"]
	if mailUsername != "" {
		Props.Mail.Username = mailUsername
	}
	mailPassword := secretEnvs["PG_MAIL_PASSWORD"]
	if mailPassword != "" {
		Props.Mail.Password = mailPassword
	}
}

func loadSecrets() (map[string]string, error) {
	var fd uintptr = 3 // file descriptor 3
	pipeFile := os.NewFile(fd, "env_pipe")
	if pipeFile == nil {
		return nil, fmt.Errorf("invalid pipe file descriptor: %d", fd)
	}
	defer pipeFile.Close()

	raw, err := io.ReadAll(pipeFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read pipe: %s", err)
	}

	envMap := make(map[string]string)
	if err := json.Unmarshal(raw, &envMap); err != nil {
		return nil, fmt.Errorf("failed to decode JSON: %s", err)
	}

	return envMap, nil
}
