package senses

import (
	"testing"

	"github.com/Tnze/go-mc/level/block"
)

func TestEveryBlockNameExistsInGoMC(t *testing.T) {
	exists := make(map[string]bool, len(block.StateList))
	for _, state := range block.StateList {
		exists[state.ID()] = true
	}
	for name := range blockKinds {
		if !exists[name] {
			t.Errorf("block table name %s does not exist in go-mc", name)
		}
	}
}

func TestWoodNamesMeanLogsAndPlanks(t *testing.T) {
	expected := make(map[string]bool)
	for _, species := range []string{"oak", "spruce", "birch", "jungle", "acacia", "dark_oak", "mangrove", "cherry"} {
		for _, name := range []string{
			"minecraft:" + species + "_log",
			"minecraft:" + species + "_planks",
			"minecraft:" + species + "_wood",
			"minecraft:stripped_" + species + "_log",
			"minecraft:stripped_" + species + "_wood",
		} {
			expected[name] = true
		}
	}
	for _, species := range []string{"crimson", "warped"} {
		for _, name := range []string{
			"minecraft:" + species + "_stem",
			"minecraft:" + species + "_planks",
			"minecraft:" + species + "_hyphae",
			"minecraft:stripped_" + species + "_stem",
			"minecraft:stripped_" + species + "_hyphae",
		} {
			expected[name] = true
		}
	}
	for _, name := range []string{"minecraft:bamboo_block", "minecraft:stripped_bamboo_block", "minecraft:bamboo_planks", "minecraft:bamboo_mosaic"} {
		expected[name] = true
	}
	for name, mask := range blockKinds {
		if mask&woodMask != 0 && !expected[name] {
			t.Errorf("unexpected wood block %s", name)
		}
	}
	for name := range expected {
		if blockKinds[name]&woodMask == 0 {
			t.Errorf("missing wood block %s", name)
		}
	}
}

func TestStoneNamesMeanStoneToolMaterial(t *testing.T) {
	expected := map[string]bool{
		"minecraft:stone": true, "minecraft:cobblestone": true,
		"minecraft:deepslate": true, "minecraft:cobbled_deepslate": true,
		"minecraft:blackstone": true,
	}
	for name, mask := range blockKinds {
		if mask&stoneMask != 0 && !expected[name] {
			t.Errorf("unexpected stone-tool material %s", name)
		}
	}
	for name := range expected {
		if blockKinds[name]&stoneMask == 0 {
			t.Errorf("missing stone-tool material %s", name)
		}
	}
}

func TestFoodAnimalsDropFood(t *testing.T) {
	expected := map[string]bool{
		"minecraft:cow": true, "minecraft:mooshroom": true,
		"minecraft:pig": true, "minecraft:sheep": true,
		"minecraft:chicken": true, "minecraft:rabbit": true,
		"minecraft:cod": true, "minecraft:salmon": true,
		"minecraft:tropical_fish": true, "minecraft:pufferfish": true,
		"minecraft:polar_bear": true, "minecraft:goat": true,
	}
	for name, info := range creatureKinds {
		if info.mask&foodMask != 0 && !expected[name] {
			t.Errorf("unexpected food animal %s", name)
		}
	}
	for name := range expected {
		if creatureKinds[name].mask&foodMask == 0 {
			t.Errorf("missing food animal %s", name)
		}
	}
}

func TestRequiredKindsHaveNames(t *testing.T) {
	for _, name := range []string{
		"minecraft:oak_log", "minecraft:wheat", "minecraft:stone",
		"minecraft:coal_ore", "minecraft:iron_ore", "minecraft:diamond_ore",
		"minecraft:lava", "minecraft:fire", "minecraft:cactus",
	} {
		if blockKinds[name] == 0 {
			t.Errorf("required block %s has no kind", name)
		}
	}
	for _, name := range []string{"minecraft:cow", "minecraft:zombie", "minecraft:creeper"} {
		if creatureKinds[name].mask == 0 {
			t.Errorf("required creature %s has no kind", name)
		}
	}
	if foodItems["minecraft:apple"] == 0 || usefulItems["minecraft:diamond_pickaxe"] == 0 {
		t.Error("dropped food and useful item tables are incomplete")
	}
}
