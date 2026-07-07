package queue

import (
	"testing"

	"github.com/go-stomp/stomp/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type StompTestSuite struct {
	baseSuite
	container testcontainers.Container
	backend   *StompBackend
}

func (suite *StompTestSuite) SetupSuite() {
	c, addr := startContainer(suite.T(), "docker.io/itzg/rabbitmq-stomp", "61613",
		wait.ForLog("Server startup complete"))

	b, err := NewStompBackend(addr, stomp.ConnOpt.Host("/"))
	suite.Require().NoError(err)

	suite.container = c
	suite.backend = b
}

func (suite *StompTestSuite) TearDownSuite() {
	if suite.backend != nil {
		_ = suite.backend.Close()
	}

	terminateContainer(suite.T(), suite.container)
}

func (suite *StompTestSuite) SetupTest() {
	Use(suite.backend)
}

func TestStompTestSuite(t *testing.T) {
	suite.Run(t, new(StompTestSuite))
}

func TestInvalidStompUrl(t *testing.T) {
	b, err := NewStompBackend("https://google.com")
	assert.NotNil(t, err)
	assert.Nil(t, b)
}
