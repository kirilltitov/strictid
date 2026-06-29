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
	// Output: P__zuYa75Z5
}

func ExampleParse() {
	id, _ := strictid.Parse("P__zuYa75Z5")
	fmt.Println(id.ShardNumber(), id.Identifier(), id.EntityKind())
	// Output: 1337 42 P
}

// Page is an example entity type for IDOf.
type Page struct{}

func (Page) IDPrefix() string { return "P" }

func ExampleIDOf() {
	pageID, err := strictid.ParseIDOf[Page]("P__zuYa75Z5")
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
	// P__zuYa75Z5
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
