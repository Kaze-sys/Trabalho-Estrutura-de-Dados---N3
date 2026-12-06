package modelos

import (
	"errors"
	"strings"
)

type Musica struct {
	ID           int    `json:"id"`
	Titulo       string `json:"titulo"`
	Artista      string `json:"artista"`
	Arquivo      string `json:"arquivo"`
	URLAudio     string `json:"urlAudio"`
	Demonstracao bool   `json:"demonstracao"`
}

func (m Musica) Validar() error {
	if strings.TrimSpace(m.Titulo) == "" {
		return errors.New("titulo da musica e obrigatorio")
	}
	if strings.TrimSpace(m.Artista) == "" {
		return errors.New("artista da musica e obrigatorio")
	}
	if strings.TrimSpace(m.Arquivo) == "" {
		return errors.New("arquivo de audio e obrigatorio")
	}
	return nil
}
