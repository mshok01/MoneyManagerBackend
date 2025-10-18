package utils

import (
	"strings"

	"net/url"

	log "github.com/sirupsen/logrus"
)

func GetPathFromUrl(rawUrl string) string {
	separator := GetDefaultBucketName() + "/o/"
	split := strings.Split(rawUrl, separator)
	if len(split) > 1 {
		// remove query params after first question mark
		cleanedQueryParamsPath := strings.Split(split[1], "?")
		// convert back url encoded characters
		decodedUrlFilePath, err := url.QueryUnescape(cleanedQueryParamsPath[0])
		if err != nil {
			log.Error(err)
			return ""
		}
		return decodedUrlFilePath
	}
	return ""
}
