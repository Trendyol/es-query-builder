package tests_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"

	"integration-tests/constants"
	"integration-tests/container"
	"integration-tests/model"
	"integration-tests/repository"
	testdataprovider "integration-tests/test-data-provider"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
	"github.com/stretchr/testify/suite"
)

func TestSuiteES_v7_10_2(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v7_10_2})
}

func TestSuiteES_v7_14_2(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v7_14_2})
}

func TestSuiteES_v7_15_0(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v7_15_0})
}

func TestSuiteES_v7_17_28(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v7_17_28})
}

func TestSuiteES_v8_11_4(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v8_11_4})
}

func TestSuiteES_v8_13_4(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v8_13_4})
}

func TestSuiteES_v8_15_0(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v8_15_0})
}

func TestSuiteES_v8_17_10(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v8_17_10})
}

func TestSuiteES_v9_0_0(t *testing.T) {
	suite.Run(t, &testSuite{esImage: container.ElasticsearchImage_v9_0_0})
}

type testSuite struct {
	suite.Suite
	TestContext                    context.Context
	ElasticContainer               *container.ElasticsearchContainer
	ESClient                       *elasticsearch.Client
	FooElasticsearchRepository     repository.BaseGenericRepository[string, model.FooDocument]
	PokedexElasticsearchRepository repository.BaseGenericRepository[string, model.Pokemon]
	esImage                        string
}

func (s *testSuite) SetupSuite() {
	s.TestContext = context.Background()

	s.ElasticContainer = container.NewContainer(s.TestContext, s.esImage)
	err := s.ElasticContainer.Run()
	if err != nil {
		fmt.Printf("error starting elasticsearch container. err %s", err.Error())
		s.T().FailNow()
	}

	cfg := elasticsearch.Config{
		Addresses: []string{s.ElasticContainer.Host()},
		Logger: &elastictransport.ColorLogger{
			Output: os.Stdout,
		},
		DiscoverNodesOnStart: false,
		Interceptors: []elastictransport.InterceptorFunc{
			func(next elastictransport.RoundTripFunc) elastictransport.RoundTripFunc {
				return func(req *http.Request) (*http.Response, error) {
					res, err := next(req)
					if err == nil && res != nil {
						if res.Header.Get("X-Elastic-Product") == "" {
							res.Header.Set("X-Elastic-Product", "Elasticsearch")
						}
					}
					return res, err
				}
			},
		},
	}
	s.ESClient, err = elasticsearch.NewClient(cfg)

	// create repositories
	s.FooElasticsearchRepository = repository.NewFooElasticsearchRepository(s.ESClient)
	s.PokedexElasticsearchRepository = repository.NewPokedexElasticsearchRepository(s.ESClient)

	// create indicies
	s.createIndexRequest(constants.TestIndex, &model.FooDocument{})
	s.createIndexRequest(constants.PokemonIndex, &model.Pokemon{})

	// fill incidies
	pokemonData, err := testdataprovider.PokemonTestData()
	if err != nil {
		s.T().FailNow()
	}
	if err := s.PokedexElasticsearchRepository.BulkInsert(s.TestContext, pokemonData...); err != nil {
		s.T().Fatal(err)
	}
}

func (s *testSuite) TearDownSuite() {
	if err := s.ElasticContainer.TerminateContainer(); err != nil {
		s.T().FailNow()
	}
}

func (s *testSuite) createIndexRequest(indexName string, index repository.ElasticsearchIndex) {
	indexBody, err := repository.CreateIndexBody(index)
	if err != nil {
		fmt.Printf("#createIndexRequest - error generating index body. err %s\n", err.Error())
		s.T().FailNow()
	}
	indicesRequest := esapi.IndicesCreateRequest{
		Index: indexName,
		Body:  indexBody,
	}
	res, err := indicesRequest.Do(s.TestContext, s.ESClient)
	if err != nil {
		fmt.Printf("#createIndexRequest - error creating index. err %s\n", err.Error())
		s.T().FailNow()
	}
	defer res.Body.Close()
	if res.IsError() {
		fmt.Printf("#createIndexRequest - error creating index. status %d: %s\n", res.StatusCode, res.String())
		s.T().FailNow()
	}
}
