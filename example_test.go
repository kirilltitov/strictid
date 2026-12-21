package strictid_test

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/kirilltitov/strictid"
)

func ExampleNew() {
	id, _ := strictid.New(1337, 42, "P")
	fmt.Println(id)
	// Output: P_zuYa75Z5
}

func ExampleNew_legacySeparator() {
	// Identifiers issued before the format change pad the prefix zone: "P__zuYa75Z5".
	id, _ := strictid.New(1337, 42, "P", strictid.WithSeparatorMode(strictid.Legacy))
	fmt.Println(id)
	// Output: P__zuYa75Z5
}

func ExampleParse() {
	// The default mode accepts both spellings and keeps the input as it was given.
	modern, _ := strictid.Parse("P_zuYa75Z5")
	legacy, _ := strictid.Parse("P__zuYa75Z5")
	fmt.Println(modern.ShardNumber(), modern.Identifier(), modern.EntityKind())
	fmt.Println(legacy, modern.Equal(legacy))
	// Output:
	// 1337 42 P
	// P__zuYa75Z5 true
}

// Page is an example entity type for IDOf.
type Page struct{}

func (Page) IDPrefix() string { return "P" }

func ExampleIDOf() {
	pageID, err := strictid.ParseIDOf[Page]("P_zuYa75Z5")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(pageID)

	// An ID with the wrong prefix is rejected at wrap time.
	userID, _ := strictid.New(1337, 42, "U")
	_, err = strictid.NewIDOf[Page](userID)
	fmt.Println(errors.Is(err, strictid.ErrWrongIDPrefix))
	// Output:
	// P_zuYa75Z5
	// true
}

func ExampleNewExternalUUID() {
	u := uuid.MustParse("f47ac10b-58cc-4372-b567-0e02b2c3d479")
	id, _ := strictid.NewExternalUUID(u)
	fmt.Println(id)

	back, ok := id.ExternalUUID()
	fmt.Println(ok, back)
	// Output:
	// _U_fa33IoDBnFpwLjvPyqgSHXkrU
	// true f47ac10b-58cc-4372-b567-0e02b2c3d479
}
