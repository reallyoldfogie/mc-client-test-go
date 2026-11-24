package testenv_test

import (
	"context"
	"testing"

	"github.com/reallyoldfogie/mc-client-test-go/testenv"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Embedding an unset RCON makes unexpected Close/Reconnect calls fail as well.
type recordingRCON struct {
	testenv.RCON
	commands []string
}

func (client *recordingRCON) Exec(_ context.Context, command string) (string, error) {
	client.commands = append(client.commands, command)
	return "ok", nil
}

func TestNewRCONHelperDoesNotProbeServer(t *testing.T) {
	client := &recordingRCON{}
	var helper testenv.RCONHelper = testenv.NewRCONHelper(client, testenv.MinecraftVersion("1.21.5"))

	require.NotNil(t, helper)
	require.Empty(t, client.commands, "construction must not execute a version probe")

	ctx := context.Background()
	command := helper.SetTime(ctx, "day")
	require.Empty(t, client.commands, "command construction must remain deferred")

	response, err := command.Exec(ctx)
	require.NoError(t, err)
	assert.Equal(t, "ok", response)
	assert.Equal(t, []string{"time set day"}, client.commands)
}

func TestSetGameruleUsesSuppliedVersion(t *testing.T) {
	testCases := []struct {
		name     string
		version  testenv.MinecraftVersion
		rule     string
		expected string
	}{
		{name: "vanilla_fabric_1_21_5", version: "1.21.5", rule: "doDaylightCycle", expected: "doDaylightCycle"},
		{name: "before_boundary", version: "1.21.10", rule: "doDaylightCycle", expected: "doDaylightCycle"},
		{name: "at_boundary", version: "1.21.11", rule: "doDaylightCycle", expected: "minecraft:do_daylight_cycle"},
		{name: "renamed_rule", version: "1.21.11", rule: "doMobSpawning", expected: "minecraft:spawn_mobs"},
		{name: "snake_case_fallback", version: "1.21.11", rule: "randomTickSpeed", expected: "minecraft:random_tick_speed"},
		{name: "two_component_version", version: "1.21", rule: "keepInventory", expected: "keepInventory"},
		{name: "numeric_comparison", version: "1.9.4", rule: "keepInventory", expected: "keepInventory"},
		{name: "year_based_version", version: "26.1", rule: "keepInventory", expected: "minecraft:keep_inventory"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			client := &recordingRCON{}
			helper := testenv.NewRCONHelper(client, testCase.version)
			ctx := context.Background()
			command := helper.SetGamerule(ctx, testCase.rule, "false")

			require.Empty(t, client.commands)
			assert.Equal(t, "gamerule "+testCase.expected+" false", command.Cmd)
			_, err := command.Exec(ctx)
			require.NoError(t, err)
			assert.Equal(t, []string{command.Cmd}, client.commands)
		})
	}
}
