package queue

import (
	"testing"

	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type RedisTestSuite struct {
	baseSuite
	container testcontainers.Container
	backend   *RedisBackend
}

func (suite *RedisTestSuite) SetupSuite() {
	c, addr := startContainer(suite.T(), "docker.io/library/redis:alpine", "6379",
		wait.ForListeningPort("6379/tcp"))

	b, err := NewRedisBackend("redis://" + addr)
	suite.Require().NoError(err)

	suite.container = c
	suite.backend = b
}

func (suite *RedisTestSuite) TearDownSuite() {
	terminateContainer(suite.T(), suite.container)
}

func (suite *RedisTestSuite) SetupTest() {
	Use(suite.backend)
}

func TestRedisTestSuite(t *testing.T) {
	suite.Run(t, new(RedisTestSuite))
}
