package storegateway

import (
	storeapi "github.com/coenddt/store-api-go"
	storegraphql "github.com/coenddt/store-graphql/go"
)

func storeAPIOptions(prefix string) storeapi.Options {
	return storeapi.Options{Prefix: prefix}
}

func graphqlOptions() storegraphql.Options {
	return storegraphql.Options{Schemas: []map[string]any{testUserDefn()}}
}

func testUserDefn() map[string]any {
	return map[string]any{"name": "User", "fields": map[string]any{"name": map[string]any{"type": "string"}}}
}
