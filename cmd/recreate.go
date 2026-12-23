package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jkandasa/containerctl/internal/config"
	"github.com/jkandasa/containerctl/internal/reconcile"
	rt "github.com/jkandasa/containerctl/internal/runtime"
)

var (
	flagRecreateAll    bool
	flagRecreateFollow bool
)

var recreateCmd = &cobra.Command{
	Use:   "recreate <name...> | --all | -l selector",
	Short: "Recreate containers from current config (stop, remove, create, start)",
	Args:  cobra.ArbitraryArgs,
	RunE:  runRecreate,
}

func init() {
	rootCmd.AddCommand(recreateCmd)
	recreateCmd.Flags().BoolVar(&flagRecreateAll, "all", false, "recreate all managed containers in the project")
	recreateCmd.Flags().BoolVar(&flagRecreateFollow, "follow", false, "follow log output after recreating (single container only)")
	addLabelFlag(recreateCmd)
}

func runRecreate(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	stack, err := config.Load(flagFile)
	if err != nil {
		return err
	}
	if flagProject != "" {
		stack.Project = flagProject
	}

	names, _, err := selectContainerNames(stack, args, flagLabels, true, flagRecreateAll, false)
	if err != nil {
		return err
	}
	if flagRecreateFollow && len(names) != 1 {
		return fmt.Errorf("--follow requires exactly one container name")
	}

	runtime, err := runtimeFrom(stack)
	if err != nil {
		return err
	}
	defer runtime.Close()

	if err := pingRuntime(ctx, runtime); err != nil {
		return err
	}

	for _, name := range names {
		c := stack.ContainerByName(name)
		if c == nil {
			return fmt.Errorf("container %q not found in %s", name, flagFile)
		}

		fullName := config.ContainerFullName(stack.Project, name)
		info, err := runtime.InspectContainer(ctx, fullName)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		if info == nil {
			return fmt.Errorf("%s: not found (run apply to create it first)", name)
		}
		if info.Labels[rt.LabelManaged] != "true" {
			return fmt.Errorf("%s is not managed by containerctl", name)
		}

		fmt.Printf("  %-20s stopping...\n", name)
		if err := runtime.StopContainer(ctx, info.ID, 10*time.Second); err != nil {
			return fmt.Errorf("stop %s: %w", name, err)
		}
		if err := runtime.RemoveContainer(ctx, info.ID, false); err != nil {
			return fmt.Errorf("remove %s: %w", name, err)
		}

		spec, err := reconcile.ContainerSpecFrom(stack.Project, c)
		if err != nil {
			return err
		}

		fmt.Printf("  %-20s creating...\n", name)
		id, err := runtime.CreateContainer(ctx, spec)
		if err != nil {
			return fmt.Errorf("create %s: %w", name, err)
		}
		if err := runtime.StartContainer(ctx, id); err != nil {
			return fmt.Errorf("start %s: %w", name, err)
		}
		fmt.Printf("  %-20s recreated → running\n", name)
	}
	if flagRecreateFollow {
		return followContainerLogs(ctx, runtime, stack, names[0])
	}
	return nil
}
