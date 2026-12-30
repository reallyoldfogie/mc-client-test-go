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
		{name: "at_boundary", version: "1.21.11", rule: "doDaylightCycle", expected: "minecraft:advance_time"},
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

// The 1.21.11 names below were each confirmed on a live 1.21.11 server;
// the old snake_case guesses (do_weather_cycle, do_fire_tick, ...) answer
// "Incorrect argument" there.
func TestSetGameruleUsesRenamed1_21_11Names(t *testing.T) {
	testCases := []struct {
		rule, value, expected string
	}{
		{"doWeatherCycle", "false", "gamerule minecraft:advance_weather false"},
		{"doInsomnia", "false", "gamerule minecraft:spawn_phantoms false"},
		{"doPatrolSpawning", "false", "gamerule minecraft:spawn_patrols false"},
		{"doTraderSpawning", "false", "gamerule minecraft:spawn_wandering_traders false"},
		{"doTileDrops", "true", "gamerule minecraft:block_drops true"},
		{"commandModificationBlockLimit", "65536", "gamerule minecraft:max_block_modifications 65536"},
		{"doFireTick", "false", "gamerule minecraft:fire_spread_radius_around_player 0"},
		{"doFireTick", "true", "gamerule minecraft:fire_spread_radius_around_player 128"},
		{"disableRaids", "true", "gamerule minecraft:raids false"},
		{"disableRaids", "false", "gamerule minecraft:raids true"},
		{"mobGriefing", "false", "gamerule minecraft:mob_griefing false"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.rule+"="+testCase.value, func(t *testing.T) {
			helper := testenv.NewRCONHelper(&recordingRCON{}, "1.21.11")
			assert.Equal(t, testCase.expected, helper.SetGamerule(context.Background(), testCase.rule, testCase.value).Cmd)
		})
	}
}

func TestSetGameruleKeepsOldNamesAndValuesBefore1_21_11(t *testing.T) {
	helper := testenv.NewRCONHelper(&recordingRCON{}, "1.21.10")
	assert.Equal(t, "gamerule doFireTick false", helper.SetGamerule(context.Background(), "doFireTick", "false").Cmd)
	assert.Equal(t, "gamerule disableRaids true", helper.SetGamerule(context.Background(), "disableRaids", "true").Cmd)
}
