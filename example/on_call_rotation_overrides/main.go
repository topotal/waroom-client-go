package main

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"

	"github.com/topotal/waroom-client-go/waroom"
)

func main() {
	// The rotation UUID is rotations[].UUID of an on-call team (c.OnCallTeams.Get).
	rotationUUID := uuid.MustParse("<rotation-uuid>")

	listOverrides(rotationUUID)
	// createOverride(rotationUUID, "auth0|1234567890", "2026-12-08T09:00:00+09:00", "2026-12-09T09:00:00+09:00", "Covering for a trip")
}

func listOverrides(rotationUUID uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	param := waroom.ListOnCallRotationOverridesParams{
		RotationUUID: rotationUUID,
	}
	// Also return overrides that have already ended.
	param.IncludeExpired.SetTo(true)

	//TODO: pagination
	res, err := c.OnCallRotationOverrides.List(ctx, param)
	if err != nil {
		log.Fatal(err)
	}

	for _, override := range res {
		fmt.Println(override.UUID)
		fmt.Println(override.User.Nickname, override.StartAt, override.EndAt)
		if replaced, ok := override.ReplacedUser.Get(); ok {
			fmt.Println("replaces", replaced.Nickname)
		}
		if reason, ok := override.Reason.Get(); ok {
			fmt.Println(reason)
		}
	}
}

func createOverride(rotationUUID uuid.UUID, userSub, startAt, endAt, reason string) {
	ctx := context.Background()
	c := newClient()

	param := waroom.CreateOnCallRotationOverrideParams{
		RotationUUID: rotationUUID,
	}

	body := waroom.CreateOnCallRotationOverrideReq{
		UserSub: userSub,
		StartAt: startAt,
		EndAt:   endAt,
		Reason:  waroom.NewOptNilString(reason),
	}

	res, err := c.OnCallRotationOverrides.Create(ctx, body, param)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(res.UUID)
	fmt.Println(res.User.Nickname, res.StartAt, res.EndAt)
}

func updateOverride(rotationUUID, id uuid.UUID, endAt string) {
	ctx := context.Background()
	c := newClient()

	param := waroom.UpdateOnCallRotationOverrideParams{
		RotationUUID: rotationUUID,
		UUID:         id,
	}

	body := waroom.UpdateOnCallRotationOverrideReq{
		EndAt: waroom.NewOptString(endAt),
	}
	// Clear the reason.
	body.Reason.SetToNull()

	override, err := c.OnCallRotationOverrides.Update(ctx, body, param)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(override)
}

func deleteOverride(rotationUUID, id uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	param := waroom.DeleteOnCallRotationOverrideParams{
		RotationUUID: rotationUUID,
		UUID:         id,
	}
	if err := c.OnCallRotationOverrides.Delete(ctx, param); err != nil {
		log.Fatal(err)
	}
}

func newClient() *waroom.Client {
	ctx := context.Background()

	client, err := waroom.NewClient(ctx,
		waroom.WithBaseURL("https://api.staging.waroom.com"),
		waroom.WithUserAgent("waroom-sdk-go/0.0.1"),
		waroom.WithRequestDump(),
		waroom.WithResponseDump(),
	)

	if err != nil {
		log.Fatal(err)
	}

	return client
}
