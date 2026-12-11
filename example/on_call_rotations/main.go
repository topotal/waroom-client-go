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

	getRotation(rotationUUID)
	// teamUUID := uuid.MustParse("<team-uuid>")
	// createRotation(teamUUID, "auth0|1234567890")
	// reorderRotations(teamUUID, []uuid.UUID{uuid.MustParse("<rotation-uuid-1>"), uuid.MustParse("<rotation-uuid-2>")})
}

func getRotation(id uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	rotation, err := c.OnCallRotations.Get(ctx, waroom.GetOnCallRotationParams{UUID: id})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(rotation.UUID, rotation.TeamUUID, rotation.Position)
	fmt.Println(rotation.Timezone, rotation.IntervalDays, rotation.ShiftHandoffTime)
	for _, p := range rotation.Participants {
		fmt.Println(p.Position.Or(-1), p.User.Nickname, p.Absent)
	}
	if onDuty, ok := rotation.OnDutyParticipant.Get(); ok {
		fmt.Println("on duty:", onDuty.User.Nickname)
	}
}

// createRotation adds a weekend rotation, handed off every day at 09:00, to
// the end of the team's rotations.
func createRotation(teamUUID uuid.UUID, userSub string) {
	ctx := context.Background()
	c := newClient()

	body := waroom.CreateOnCallRotationReq{
		Timezone:         "Asia/Tokyo",
		StartedAt:        "2026-12-05T09:00:00+09:00",
		ShiftHandoffTime: "09:00",
		IntervalDays:     waroom.NewOptInt(1),
		Participants: []waroom.CreateOnCallRotationParticipantReq{
			{UserSub: userSub, Position: 0},
		},
		TimeSlots: []waroom.CreateOnCallRotationTimeSlotReq{
			{DayOfWeek: 0, StartTime: "00:00", EndTime: "23:59"},
			{DayOfWeek: 6, StartTime: "00:00", EndTime: "23:59"},
		},
	}

	rotation, err := c.OnCallRotations.Create(ctx, body, waroom.CreateOnCallRotationParams{UUID: teamUUID})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rotation.UUID, rotation.Position)
}

func updateRotation(id uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	body := waroom.UpdateOnCallRotationReq{
		ShiftHandoffTime: waroom.NewOptString("10:00"),
		// An empty slice clears the time slots (always active); nil keeps them.
		TimeSlots: []waroom.UpdateOnCallRotationTimeSlotReq{},
	}

	rotation, err := c.OnCallRotations.Update(ctx, body, waroom.UpdateOnCallRotationParams{UUID: id})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(rotation)
}

func deleteRotation(id uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	if err := c.OnCallRotations.Delete(ctx, waroom.DeleteOnCallRotationParams{UUID: id}); err != nil {
		log.Fatal(err)
	}
}

// reorderRotations sets the order of all the rotations of a team. The
// rotation that comes first is called when active time slots overlap.
func reorderRotations(teamUUID uuid.UUID, rotationUUIDs []uuid.UUID) {
	ctx := context.Background()
	c := newClient()

	team, err := c.OnCallTeams.UpdateRotationOrder(ctx, waroom.UpdateOnCallRotationOrderReq{
		RotationUuids: rotationUUIDs,
	}, waroom.UpdateOnCallRotationOrderParams{UUID: teamUUID})
	if err != nil {
		log.Fatal(err)
	}

	for _, r := range team.Rotations {
		fmt.Println(r.Position, r.UUID)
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
