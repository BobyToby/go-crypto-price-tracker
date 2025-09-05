package main

import (
	"time"

	"github.com/sirupsen/logrus"
)

type LogginService struct {
	next PriceFetcher
}

func NewLogginService(next PriceFetcher) PriceFetcher {
	return &LogginService{
		next: next,
	}
}

func (s *LogginService) FetchBTC(c *Context) (price float64, err error) {
	defer func(begin time.Time) {
		logrus.WithFields(logrus.Fields{
			"took":  time.Since(begin),
			"err":   err,
			"price": price,
		}).Info("get price")
	}(time.Now())

	return s.next.FetchBTC(c)
}
