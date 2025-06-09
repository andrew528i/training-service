package shared

import (
	"testing"

	"github.com/stretchr/testify/suite"
)

type ClickhouseSuite struct {
	Suite[any]
}

func (s *ClickhouseSuite) SetupSuite() {
	s.ClickhouseEnabled = true
	s.Suite.SetupSuite()
}

func (s *ClickhouseSuite) TestConnectClickhouse() {
	clickhouseConn, err := ConnectClickhouse(s.Ctx, s.Config.Clickhouse)
	s.Require().NoError(err)
	s.Require().NotNil(clickhouseConn)

	var result []struct {
		Version string `ch:"version"`
	}
	err = clickhouseConn.Select(s.Ctx, &result, "SELECT version() as version;")

	s.Require().Len(result, 1)
	s.Require().NotEmpty(result[0].Version)
}

func TestClickhouseSuite(t *testing.T) {
	suite.Run(t, new(ClickhouseSuite))
}
