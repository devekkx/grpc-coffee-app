package pagination

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

type Token struct {
	Offset int
}

func Encode(offset int) string {
	raw := fmt.Sprintf("offset:%d", offset)
	return base64.StdEncoding.EncodeToString([]byte(raw))
}

func Decode(token string) (*Token, error) {
	b, err := base64.StdEncoding.DecodeString(token)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 || parts[0] != "offset" {
		return nil, fmt.Errorf("invalid token format")
	}
	offset, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, err
	}
	return &Token{Offset: offset}, nil
}
