# Usage
```go
// core
type UserStore interface {
	store.Store[User]
}

// user.go
func NewStore(
	postgresClient *postgres.Client,
) core.UserStore {
    // just postgres store constructor
	return store.NewPostgresStore[core.User](postgresClient)
}
```
Store structure:
```
internal
- data
-- store
--- user
--|- specs
--|-- queries
--|-- commands
--|- user.go
```

If you want to override some methods:
```go
type userStore struct {
	store.Store[core.User]

	postgresClient *postgres.Client
}

func NewStore(
	postgresClient *postgres.Client,
) core.UserStore {
	return &userStore{
		Store:          store.NewPostgresStore[core.User](postgresClient),
		postgresClient: postgresClient,
	}
}

func (s *userStore) AddBySpec(
	ctx context.Context,
	spec data.Specification,
) (core.User, error) {
    // your realization
	return core.User{}, nil
}
```