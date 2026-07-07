package queue

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type AMQPTestSuite struct {
	baseSuite
	container testcontainers.Container
	backend   *AMQPBackend
}

func (suite *AMQPTestSuite) SetupSuite() {
	c, addr := startContainer(suite.T(), "docker.io/itzg/rabbitmq-stomp", "5672",
		wait.ForLog("Server startup complete"))

	b, err := NewAMQPBackend("amqp://" + addr)
	suite.Require().NoError(err)

	suite.container = c
	suite.backend = b
}

func (suite *AMQPTestSuite) TearDownSuite() {
	terminateContainer(suite.T(), suite.container)
}

func (suite *AMQPTestSuite) SetupTest() {
	Use(suite.backend)
}

func TestAMQPTestSuite(t *testing.T) {
	suite.Run(t, new(AMQPTestSuite))
}

func TestInvalidAMQPUrl(t *testing.T) {
	b, err := NewAMQPBackend("https://google.com")
	assert.NotNil(t, err)
	assert.Nil(t, b)
}
