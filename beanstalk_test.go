package queue

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

type BeanstalkTestSuite struct {
	baseSuite
	container testcontainers.Container
	backend   *BeanstalkBackend
}

func (suite *BeanstalkTestSuite) SetupSuite() {
	c, addr := startContainer(suite.T(), "docker.io/schickling/beanstalkd", "11300",
		wait.ForListeningPort("11300/tcp"))

	b, err := NewBeanstalkBackend(addr)
	suite.Require().NoError(err)

	suite.container = c
	suite.backend = b
}

func (suite *BeanstalkTestSuite) TearDownSuite() {
	terminateContainer(suite.T(), suite.container)
}

func (suite *BeanstalkTestSuite) SetupTest() {
	Use(suite.backend)
}

func TestBeanstalkTestSuite(t *testing.T) {
	suite.Run(t, new(BeanstalkTestSuite))
}

func TestInvalidBeanstalkUrl(t *testing.T) {
	b, _ := NewBeanstalkBackend("google.com")
	assert.NotNil(t, b)
	err := b.Put(randString(10), randUser())
	assert.NotNil(t, err)
	err = b.Get(randString(10), &testUser{})
	assert.NotNil(t, err)
}
