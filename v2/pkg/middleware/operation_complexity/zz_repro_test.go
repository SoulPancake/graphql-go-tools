package operation_complexity

import (
	"fmt"
	"testing"

	"github.com/wundergraph/graphql-go-tools/v2/pkg/astnormalization"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/internal/unsafeparser"
	"github.com/wundergraph/graphql-go-tools/v2/pkg/operationreport"
)

const productDefinition = `
schema { query: Query }

type Query {
  product: Product
}

type Product {
  id: ID!
  externalId: ID
  features: [ProductCharacteristic]
}

interface ProductCharacteristic {
  feature: Feature
}

type Feature {
  id: ID!
}

type LookupProductCharacteristicValue implements ProductCharacteristic {
  feature: Feature
  value: FeatureValue
}

union FeatureValue = CustomFeatureRecord

type CustomFeatureRecord {
  id: ID!
  name: String
  customFeature: CustomFeature
}

type CustomFeature {
  key: String
}

scalar String
scalar ID
scalar Boolean
`

func doOne(t *testing.T, operation string) {
	def := unsafeparser.ParseGraphqlDocumentString(productDefinition)
	op := unsafeparser.ParseGraphqlDocumentString(operation)
	report := operationreport.Report{}
	astnormalization.NormalizeOperation(&op, &def, &report)
	if report.HasErrors() {
		t.Fatal(report)
	}
	estimator := NewOperationComplexityEstimator(false)
	global, roots := estimator.Do(&op, &def, &report)
	if report.HasErrors() {
		t.Fatal(report)
	}
	fmt.Printf("global: %+v\n", global)
	for _, r := range roots {
		fmt.Printf("root: %+v\n", r)
	}
}

func TestRepro(t *testing.T) {
	t.Run("feature before spread", func(t *testing.T) {
		doOne(t, `
query ProductDetails {
  product {
    __typename
    id
    externalId
    features {
      __typename
      feature {
        __typename
        id
      }
      ... on LookupProductCharacteristicValue {
        __typename
        value {
          __typename
          ... on CustomFeatureRecord {
            __typename
            customFeature {
              __typename
              key
            }
            id
            name
          }
        }
      }
    }
  }
}`)
	})
	t.Run("no feature", func(t *testing.T) {
		doOne(t, `
query ProductDetails {
  product {
    __typename
    id
    externalId
    features {
      __typename
      ... on LookupProductCharacteristicValue {
        __typename
        value {
          __typename
          ... on CustomFeatureRecord {
            __typename
            customFeature {
              __typename
              key
            }
            id
            name
          }
        }
      }
    }
  }
}`)
	})
	t.Run("feature after spread", func(t *testing.T) {
		doOne(t, `
query ProductDetails {
  product {
    __typename
    id
    externalId
    features {
      __typename
      ... on LookupProductCharacteristicValue {
        __typename
        value {
          __typename
          ... on CustomFeatureRecord {
            __typename
            customFeature {
              __typename
              key
            }
            id
            name
          }
        }
      }
      feature {
        __typename
        id
      }
    }
  }
}`)
	})
}
