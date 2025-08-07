package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"slices"
	"time"

	"github.com/viam-labs/motion-tools/client/client"
	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/motionplan/armplanning"
	"go.viam.com/rdk/referenceframe"
	"go.viam.com/rdk/spatialmath"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Printf("usage: %s plan_request.json\n", os.Args[0])
		os.Exit(1)
	}
	if err := exec.Command("open", "-a", "Google Chrome", "http://localhost:5173/").Run(); err != nil {
		log.Fatal(err.Error())
	}
	ctx := context.Background()
	logger := logging.NewDebugLogger(os.Args[0])
	b, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal("0: " + err.Error())
	}
	var planRequest armplanning.PlanRequest
	if err := json.Unmarshal(b, &planRequest); err != nil {
		log.Fatal("1: " + err.Error())
	}
	if len(planRequest.Goals) != 1 {
		log.Fatal("plan request has more than one goal")
	}
	var poses []spatialmath.Pose
	for _, p := range planRequest.Goals[0].Poses() {
		poses = append(poses, p.Pose())
	}
	time.Sleep(time.Second)
	if err := client.DrawPoses(poses, client.DefaultColorMap, true); err != nil {
		log.Fatal(err.Error())
	}

	if err := client.DrawFrameSystem(planRequest.FrameSystem, planRequest.StartState.Configuration()); err != nil {
		log.Fatal("2: " + err.Error())
	}

	frameGeomMap, err := referenceframe.FrameSystemGeometries(planRequest.FrameSystem, planRequest.StartState.Configuration())
	if err != nil {
		log.Fatal("3: " + err.Error())
	}
	namesSet := map[string]struct{}{}
	for _, geos := range frameGeomMap {
		for _, geo := range geos.Geometries() {
			namesSet[geo.Label()] = struct{}{}
		}
	}
	names := slices.Collect(maps.Keys(namesSet))

	if err := client.DrawWorldState(planRequest.WorldState, planRequest.FrameSystem, planRequest.StartState.Configuration()); err != nil {
		log.Fatal("4: " + err.Error())
	}

	plan, err := armplanning.PlanMotion(ctx, logger, &planRequest)
	if err != nil {
		log.Fatal("5: " + err.Error())
	}

	for _, t := range plan.Trajectory() {
		time.Sleep(time.Millisecond * 200)
		if err := client.RemoveSpatialObjects(names); err != nil {
			log.Fatal("6: " + err.Error())
		}
		if err := client.DrawFrameSystem(planRequest.FrameSystem, t); err != nil {
			log.Fatal("7: " + err.Error())
		}
	}
}
