package tui

import (
	"reflect"
	"testing"
)

func TestActionsPopupState_GivenSevenActions_WhenOpening_ThenItStartsVisibleWithAllActionsSelectedFromTheTop(t *testing.T) {
	subject := given_model()

	subject.OpenActionsPopup(7)

	if !subject.ActionsPopupVisible() {
		t.Fatal("expected the actions popup to be visible")
	}
	if !subject.ActionsPopupSearchActive() {
		t.Fatal("expected the actions popup search to start focused")
	}
	if subject.ActionsPopupSearchQuery() != "" {
		t.Fatalf("expected an empty search query, actual %q", subject.ActionsPopupSearchQuery())
	}

	expected := []int{0, 1, 2, 3, 4, 5, 6}
	actual := subject.ActionsPopupFilteredActionIndexes()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("expected filtered action indexes %v, actual %v", expected, actual)
	}
	if subject.ActionsPopupSelectedActionIndex() != 0 {
		t.Fatalf("expected selected action index 0, actual %d", subject.ActionsPopupSelectedActionIndex())
	}
	if subject.ActionsPopupSelectedVisibleIndex() != 0 {
		t.Fatalf("expected selected visible action index 0, actual %d", subject.ActionsPopupSelectedVisibleIndex())
	}
}

func TestActionsPopupState_GivenFilteredIndexes_WhenMovingSelection_ThenItMovesWithinTheVisibleMatches(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(7)
	subject.UpdateActionsPopupSearch("review", []int{2, 3, 4})

	subject.MoveActionsPopupSelectionDown()
	if subject.ActionsPopupSelectedActionIndex() != 3 {
		t.Fatalf("expected selected action index 3, actual %d", subject.ActionsPopupSelectedActionIndex())
	}

	subject.MoveActionsPopupSelectionDown()
	if subject.ActionsPopupSelectedActionIndex() != 4 {
		t.Fatalf("expected selected action index 4, actual %d", subject.ActionsPopupSelectedActionIndex())
	}

	subject.MoveActionsPopupSelectionDown()
	if subject.ActionsPopupSelectedActionIndex() != 2 {
		t.Fatalf("expected selection to wrap to filtered index 2, actual %d", subject.ActionsPopupSelectedActionIndex())
	}

	subject.MoveActionsPopupSelectionUp()
	if subject.ActionsPopupSelectedActionIndex() != 4 {
		t.Fatalf("expected selection to wrap to filtered index 4, actual %d", subject.ActionsPopupSelectedActionIndex())
	}
}

func TestActionsPopupState_GivenAllActions_WhenMovingDownPastTheLast_ThenItWrapsToTheFirst(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(3)

	for range 3 {
		subject.MoveActionsPopupSelectionDown()
	}

	expected := 0
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected selected action index %d after wrapping past the end, actual %d", expected, actual)
	}
}

func TestActionsPopupState_GivenAllActions_WhenMovingUpPastTheFirst_ThenItWrapsToTheLast(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(3)

	subject.MoveActionsPopupSelectionUp()

	expected := 2
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected selected action index %d after wrapping past the start, actual %d", expected, actual)
	}
}

func TestActionsPopupState_GivenNoFilteredMatches_WhenMovingSelection_ThenItKeepsTheSelectionUnchanged(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(3)
	subject.UpdateActionsPopupSearch("none", []int{})

	subject.MoveActionsPopupSelectionDown()
	subject.MoveActionsPopupSelectionUp()

	expected := 0
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected selected action index to stay at %d, actual %d", expected, actual)
	}
}

func TestActionsPopupState_GivenSelectedActionMissingFromTheNewFilter_WhenUpdatingSearch_ThenItClampsToTheFirstVisibleAction(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(7)
	subject.UpdateActionsPopupSearch("review", []int{2, 3, 4})
	subject.MoveActionsPopupSelectionDown()
	subject.MoveActionsPopupSelectionDown()

	subject.UpdateActionsPopupSearch("edit", []int{5, 6})

	if subject.ActionsPopupSelectedActionIndex() != 5 {
		t.Fatalf("expected selected action index 5, actual %d", subject.ActionsPopupSelectedActionIndex())
	}
	if subject.ActionsPopupSelectedVisibleIndex() != 0 {
		t.Fatalf("expected selected visible action index 0, actual %d", subject.ActionsPopupSelectedVisibleIndex())
	}
}

func TestActionsPopupState_GivenVisiblePopup_WhenClosing_ThenItClearsThePopupState(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(7)
	subject.FocusActionsPopupSearch()
	subject.UpdateActionsPopupSearch("review", []int{2, 3, 4})

	subject.CloseActionsPopup()

	if subject.ActionsPopupVisible() {
		t.Fatal("expected the actions popup to be hidden")
	}
	if subject.ActionsPopupSearchActive() {
		t.Fatal("expected the actions popup search to be unfocused")
	}
	if subject.ActionsPopupSearchQuery() != "" {
		t.Fatalf("expected an empty search query, actual %q", subject.ActionsPopupSearchQuery())
	}
	if len(subject.ActionsPopupFilteredActionIndexes()) != 0 {
		t.Fatalf("expected no filtered indexes after close, actual %v", subject.ActionsPopupFilteredActionIndexes())
	}
}

func TestActionsPopupState_GivenOneFilteredResult_WhenMovingSelection_ThenItKeepsTheOnlyResult(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(5)
	subject.UpdateActionsPopupSearch("review", []int{2})

	subject.MoveActionsPopupSelectionDown()
	subject.MoveActionsPopupSelectionUp()

	expected := 2
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected selected action index %d with one filtered result, actual %d", expected, actual)
	}
}

func TestActionsPopupState_GivenFilteredResults_WhenPagingPastTheEnd_ThenItClampsToTheLastResult(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(5)
	subject.UpdateActionsPopupSearch("review", []int{1, 2, 3})

	subject.FullPageActionsPopupDown(10)

	expected := 3
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected page down to clamp to last filtered index %d, actual %d", expected, actual)
	}
}

func TestActionsPopupState_GivenFilteredResults_WhenPagingPastTheStart_ThenItClampsToTheFirstResult(t *testing.T) {
	subject := given_model()
	subject.OpenActionsPopup(5)
	subject.UpdateActionsPopupSearch("review", []int{1, 2, 3})

	subject.FullPageActionsPopupUp(10)

	expected := 1
	actual := subject.ActionsPopupSelectedActionIndex()
	if actual != expected {
		t.Fatalf("expected page up to clamp to first filtered index %d, actual %d", expected, actual)
	}
}
