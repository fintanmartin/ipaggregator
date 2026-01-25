package ipaggregator

import "github.com/fintanmartin/ipaggregator/types"

type Provider interface {
	PopulateIPData(ipData *types.IPData) error
	Name() string
}
