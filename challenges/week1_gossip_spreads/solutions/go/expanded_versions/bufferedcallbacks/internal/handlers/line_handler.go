package handlers

import "log"

type LineHandler func(line []byte)

func (h LineHandler) HandleLine(line []byte) {
	if h != nil {
		h(line)
	}
}

func WithLogging(next LineHandler) LineHandler {
	return func(line []byte) {
		log.Printf("received line: %s", string(line))
		if next != nil {
			next(line)
		}
	}
}
