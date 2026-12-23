package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/jkandasa/containerctl/internal/config"
	rt "github.com/jkandasa/containerctl/internal/runtime"
	"github.com/jkandasa/containerctl/internal/state"
)

var (
	flagRestartAll    bool
	flagRestartFollow bool
)

var restartCmd = &cobra.Command{
	Use:   "restart <name...> | --all | -l selector",
	Short: "Stop and start containers without recreating them",
	Args:  cobra.ArbitraryArgs,
	RunE:  runRestart,
}

func init() {
	rootCmd.AddCommand(restartCmd)
	restartCmd.Flags().BoolVar(&flagRestartAll, "all", false, "restart all managed containers in the project")
	restartCmd.Flags().BoolVar(&flagRestartFollow, "follow", false, "follow log output after restarting (single container only)")
	addLabelFlag(restartCmd)
}

func runRestart(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	stack, err := config.Load(flagFile)
	if err != nil {
		return err
	}
	if flagProject != "" {
		stack.Project = flagProject
	}

	names, _, err := selectContainerNames(stack, args, flagLabels, true, flagRestartAll, false)
	if err != nil {
		return err
	}
	if flagRestartFollow && len(names) != 1 {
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

	st, err := state.Load(stack.Project)
	if err != nil {
		return err
	}

	restarted := false
	notRestarted := ""
	for _, name := range names {
		if st.IsDisabled(name) {
			fmt.Printf("  %s: skipping (persistently disabled; run 'containerctl enable %s' first)\n", name, name)
			notRestarted = fmt.Sprintf("%s is persistently disabled.", name)
			continue
		}
		fullName := config.ContainerFullName(stack.Project, name)
		info, err := runtime.InspectContainer(ctx, fullName)
		if err != nil {
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		if info == nil {
			fmt.Printf("  %s: not found (run apply to create it)\n", name)
			notRestarted = fmt.Sprintf("%s was not found.", name)
			continue
		}
		if info.Labels[rt.LabelManaged] != "true" {
			return fmt.Errorf("%s is not managed by containerctl", name)
		}
		fmt.Printf("  %-20s stopping...\n", name)
		if err := runtime.StopContainer(ctx, info.ID, 10*time.Second); err != nil {
			fmt.Printf("  %-20s failed: %v\n", name, err)
			return fmt.Errorf("stop %s: %w", name, err)
		}
		fmt.Printf("  %-20s starting...\n", name)
		if err := runtime.StartContainer(ctx, info.ID); err != nil {
			fmt.Printf("  %-20s failed: %v\n", name, err)
			return fmt.Errorf("start %s: %w", name, err)
		}
		fmt.Printf("  %-20s restarted → running\n", name)
		restarted = true
	}
	if flagRestartFollow {
		if !restarted && notRestarted == "" {
			notRestarted = fmt.Sprintf("%s was not restarted.", names[0])
		}
		return followLogsAfter(runtime, stack, names[0], restarted, notRestarted)
	}
	return nil
}
