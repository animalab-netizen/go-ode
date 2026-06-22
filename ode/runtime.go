package ode

import "fmt"

type OutputKind string

const (
	ValueKind OutputKind = "value"
	ErrorKind OutputKind = "error"
	EmptyKind OutputKind = "empty"
)

type Output[T any] interface {
	Kind() OutputKind
}

type ValueOutput[T any] struct {
	Value T
}

func (o ValueOutput[T]) Kind() OutputKind { return ValueKind }

type ErrorOutput[T any] struct {
	Err error
}

func (o ErrorOutput[T]) Kind() OutputKind { return ErrorKind }

type EmptyOutput[T any] struct{}

func (o EmptyOutput[T]) Kind() OutputKind { return EmptyKind }

func Value[T any](value T) Output[T] { return ValueOutput[T]{Value: value} }
func Error[T any](err error) Output[T] { return ErrorOutput[T]{Err: err} }
func Empty[T any]() Output[T] { return EmptyOutput[T]{} }

type OdeError struct{ Message string }

func (e OdeError) Error() string { return e.Message }

type HttpError struct {
	StatusCode int
	Message    string
}

func (e HttpError) Error() string { return fmt.Sprintf("http %d: %s", e.StatusCode, e.Message) }

type ConnectionError struct{ Message string }

func (e ConnectionError) Error() string { return e.Message }

type GuardRejectedError struct{ Message string }

func (e GuardRejectedError) Error() string { return e.Message }

type UnexpectedResponseError struct{ Message string }

func (e UnexpectedResponseError) Error() string { return e.Message }

type UseCase[P any, R any] struct {
	Guard    func(P) error
	Execute  func(P) (R, error)
	OnResult func(R) Output[R]
	OnError  func(error) Output[R]
}

func (u UseCase[P, R]) Process(param P) Output[R] {
	if u.Guard != nil {
		if err := u.Guard(param); err != nil {
			return u.handleError(err)
		}
	}

	result, err := u.Execute(param)
	if err != nil {
		return u.handleError(err)
	}

	if u.OnResult != nil {
		return u.OnResult(result)
	}

	return Value(result)
}

func (u UseCase[P, R]) handleError(err error) Output[R] {
	if u.OnError != nil {
		return u.OnError(err)
	}
	return Error[R](err)
}

type ChainUseCase[P any, I any, R any] struct {
	First  UseCase[P, I]
	Second func(I, P) (R, error)
}

func (u ChainUseCase[P, I, R]) Process(param P) Output[R] {
	firstOutput := u.First.Process(param)
	switch output := firstOutput.(type) {
	case ValueOutput[I]:
		result, err := u.Second(output.Value, param)
		if err != nil {
			return Error[R](err)
		}
		return Value(result)
	case ErrorOutput[I]:
		return Error[R](output.Err)
	default:
		return Empty[R]()
	}
}

type SequenceUseCase[P any, R any] struct {
	Step func(P) (R, error)
}

func (u SequenceUseCase[P, R]) Process(values []P) Output[[]R] {
	if len(values) == 0 {
		return Empty[[]R]()
	}

	results := make([]R, 0, len(values))
	for _, value := range values {
		result, err := u.Step(value)
		if err != nil {
			return Error[[]R](err)
		}
		results = append(results, result)
	}
	return Value(results)
}

type UseCaseDispatcher struct{}

func Dispatch[P any, R any](param P, useCase UseCase[P, R], publish func(Output[R])) Output[R] {
	output := useCase.Process(param)
	if publish != nil {
		publish(output)
	}
	return output
}

type Channel[T any] struct {
	Name   string
	Values []Output[T]
}

func (c *Channel[T]) Publish(output Output[T]) {
	c.Values = append(c.Values, output)
}

type BaseViewModel[T any] struct {
	Channels map[string]*Channel[T]
}

func NewBaseViewModel[T any]() *BaseViewModel[T] {
	return &BaseViewModel[T]{Channels: map[string]*Channel[T]{}}
}

func (v *BaseViewModel[T]) Channel(name string) *Channel[T] {
	if channel, ok := v.Channels[name]; ok {
		return channel
	}
	channel := &Channel[T]{Name: name, Values: []Output[T]{}}
	v.Channels[name] = channel
	return channel
}
