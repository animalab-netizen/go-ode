package ode

import (
	"errors"
	"testing"
)

func TestUseCaseDirectDelivery(t *testing.T) {
	useCase := UseCase[string, string]{
		Execute: func(param string) (string, error) {
			return "spotlight:" + param, nil
		},
	}

	output := useCase.Process("pikachu")
	value, ok := output.(ValueOutput[string])
	if !ok || value.Value != "spotlight:pikachu" {
		t.Fatalf("expected direct value output, got %#v", output)
	}
}

func TestChainUseCaseKeepsComparisonNarrative(t *testing.T) {
	first := UseCase[string, string]{
		Execute: func(param string) (string, error) {
			return "bulbasaur", nil
		},
	}

	chain := ChainUseCase[string, string, string]{
		First: first,
		Second: func(firstResult string, param string) (string, error) {
			return firstResult + " vs ivysaur", nil
		},
	}

	output := chain.Process("ignored")
	value, ok := output.(ValueOutput[string])
	if !ok || value.Value != "bulbasaur vs ivysaur" {
		t.Fatalf("expected chained narrative, got %#v", output)
	}
}

func TestSequenceUseCasePreservesOrder(t *testing.T) {
	sequence := SequenceUseCase[string, string]{
		Step: func(param string) (string, error) {
			return param, nil
		},
	}

	output := sequence.Process([]string{"bulbasaur", "charmander", "squirtle"})
	value, ok := output.(ValueOutput[[]string])
	if !ok {
		t.Fatalf("expected sequence value output, got %#v", output)
	}

	expected := []string{"bulbasaur", "charmander", "squirtle"}
	for index, item := range expected {
		if value.Value[index] != item {
			t.Fatalf("expected %s at index %d, got %s", item, index, value.Value[index])
		}
	}
}

func TestGuardRejectsInvalidDispatch(t *testing.T) {
	useCase := UseCase[[2]string, string]{
		Guard: func(param [2]string) error {
			if param[0] == param[1] {
				return GuardRejectedError{Message: "comparison requires distinct entries"}
			}
			return nil
		},
		Execute: func(param [2]string) (string, error) {
			return param[0] + " vs " + param[1], nil
		},
	}

	output := useCase.Process([2]string{"pikachu", "pikachu"})
	errorOutput, ok := output.(ErrorOutput[string])
	if !ok || errorOutput.Err == nil {
		t.Fatalf("expected guard rejection, got %#v", output)
	}
}

func TestDispatcherPublishes(t *testing.T) {
	useCase := UseCase[string, string]{
		Execute: func(param string) (string, error) {
			return param, nil
		},
	}

	var published Output[string]
	output := Dispatch("pikachu", useCase, func(result Output[string]) {
		published = result
	})

	if output == nil || published == nil {
		t.Fatalf("expected dispatcher to publish output")
	}
}

func TestUseCaseErrorOutput(t *testing.T) {
	useCase := UseCase[string, string]{
		Execute: func(param string) (string, error) {
			return "", errors.New("boom")
		},
	}

	output := useCase.Process("pikachu")
	if _, ok := output.(ErrorOutput[string]); !ok {
		t.Fatalf("expected error output, got %#v", output)
	}
}
