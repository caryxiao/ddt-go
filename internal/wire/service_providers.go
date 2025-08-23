package wire

import (
	"github.com/caryxiao/ddt-go/internal/blockchain"
	"github.com/google/wire"
)

// ServiceProviderSet 服务层相关的Provider集合
var ServiceProviderSet = wire.NewSet(
	wire.Struct(new(blockchain.SyncService), "*"),
)
