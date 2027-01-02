package senses

type kindMask uint16

const (
	woodMask    kindMask = 1 << Wood
	foodMask    kindMask = 1 << Food
	stoneMask   kindMask = 1 << Stone
	coalMask    kindMask = 1 << Coal
	ironMask    kindMask = 1 << Iron
	diamondMask kindMask = 1 << Diamond
	usefulMask  kindMask = 1 << UsefulItem
	dangerMask  kindMask = 1 << Danger
	hazardMask  kindMask = 1 << Hazard
)

type entityInfo struct {
	mask          kindMask
	width, height float64
}

var blockKinds = map[string]kindMask{
	"minecraft:oak_log": woodMask, "minecraft:spruce_log": woodMask,
	"minecraft:birch_log": woodMask, "minecraft:jungle_log": woodMask,
	"minecraft:acacia_log": woodMask, "minecraft:dark_oak_log": woodMask,
	"minecraft:mangrove_log": woodMask, "minecraft:cherry_log": woodMask,
	"minecraft:crimson_stem": woodMask, "minecraft:warped_stem": woodMask,
	"minecraft:stripped_oak_log": woodMask, "minecraft:stripped_spruce_log": woodMask,
	"minecraft:stripped_birch_log": woodMask, "minecraft:stripped_jungle_log": woodMask,
	"minecraft:stripped_acacia_log": woodMask, "minecraft:stripped_dark_oak_log": woodMask,
	"minecraft:stripped_mangrove_log": woodMask, "minecraft:stripped_cherry_log": woodMask,
	"minecraft:stripped_crimson_stem": woodMask, "minecraft:stripped_warped_stem": woodMask,
	"minecraft:bamboo_block": woodMask, "minecraft:stripped_bamboo_block": woodMask,
	"minecraft:oak_wood": woodMask, "minecraft:spruce_wood": woodMask,
	"minecraft:birch_wood": woodMask, "minecraft:jungle_wood": woodMask,
	"minecraft:acacia_wood": woodMask, "minecraft:dark_oak_wood": woodMask,
	"minecraft:mangrove_wood": woodMask, "minecraft:cherry_wood": woodMask,
	"minecraft:stripped_oak_wood": woodMask, "minecraft:stripped_spruce_wood": woodMask,
	"minecraft:stripped_birch_wood": woodMask, "minecraft:stripped_jungle_wood": woodMask,
	"minecraft:stripped_acacia_wood": woodMask, "minecraft:stripped_dark_oak_wood": woodMask,
	"minecraft:stripped_mangrove_wood": woodMask, "minecraft:stripped_cherry_wood": woodMask,
	"minecraft:crimson_hyphae": woodMask, "minecraft:warped_hyphae": woodMask,
	"minecraft:stripped_crimson_hyphae": woodMask, "minecraft:stripped_warped_hyphae": woodMask,
	"minecraft:oak_planks": woodMask, "minecraft:spruce_planks": woodMask,
	"minecraft:birch_planks": woodMask, "minecraft:jungle_planks": woodMask,
	"minecraft:acacia_planks": woodMask, "minecraft:dark_oak_planks": woodMask,
	"minecraft:mangrove_planks": woodMask, "minecraft:cherry_planks": woodMask,
	"minecraft:bamboo_planks": woodMask, "minecraft:bamboo_mosaic": woodMask,
	"minecraft:crimson_planks": woodMask, "minecraft:warped_planks": woodMask,

	"minecraft:wheat": foodMask, "minecraft:carrots": foodMask,
	"minecraft:potatoes": foodMask, "minecraft:beetroots": foodMask,
	"minecraft:cocoa": foodMask, "minecraft:melon": foodMask,
	"minecraft:pumpkin": foodMask, "minecraft:sweet_berry_bush": foodMask | hazardMask,

	"minecraft:stone": stoneMask, "minecraft:cobblestone": stoneMask,
	"minecraft:deepslate": stoneMask, "minecraft:cobbled_deepslate": stoneMask,
	"minecraft:blackstone": stoneMask,

	"minecraft:coal_ore": coalMask, "minecraft:deepslate_coal_ore": coalMask,
	"minecraft:coal_block": coalMask,
	"minecraft:iron_ore":   ironMask, "minecraft:deepslate_iron_ore": ironMask,
	"minecraft:raw_iron_block": ironMask, "minecraft:iron_block": ironMask,
	"minecraft:diamond_ore": diamondMask, "minecraft:deepslate_diamond_ore": diamondMask,
	"minecraft:diamond_block": diamondMask,

	"minecraft:lava": hazardMask, "minecraft:fire": hazardMask,
	"minecraft:soul_fire": hazardMask, "minecraft:cactus": hazardMask,
	"minecraft:magma_block": hazardMask, "minecraft:powder_snow": hazardMask,
}

var creatureKinds = map[string]entityInfo{
	"minecraft:cow": {foodMask, 0.9, 1.4}, "minecraft:mooshroom": {foodMask, 0.9, 1.4},
	"minecraft:pig": {foodMask, 0.9, 0.9}, "minecraft:sheep": {foodMask, 0.9, 1.3},
	"minecraft:chicken": {foodMask, 0.4, 0.7}, "minecraft:rabbit": {foodMask, 0.4, 0.5},
	"minecraft:cod": {foodMask, 0.5, 0.4}, "minecraft:salmon": {foodMask, 0.5, 0.4},
	"minecraft:tropical_fish": {foodMask, 0.5, 0.4}, "minecraft:pufferfish": {foodMask, 0.7, 0.7},
	"minecraft:polar_bear": {foodMask, 1.4, 1.4}, "minecraft:goat": {foodMask, 0.9, 1.3},

	"minecraft:zombie": {dangerMask, 0.6, 1.95}, "minecraft:husk": {dangerMask, 0.6, 1.95},
	"minecraft:drowned": {dangerMask, 0.6, 1.95}, "minecraft:zombie_villager": {dangerMask, 0.6, 1.95},
	"minecraft:skeleton": {dangerMask, 0.6, 1.99}, "minecraft:stray": {dangerMask, 0.6, 1.99},
	"minecraft:bogged": {dangerMask, 0.6, 1.99}, "minecraft:creeper": {dangerMask, 0.6, 1.7},
	"minecraft:spider": {dangerMask, 1.4, 0.9}, "minecraft:cave_spider": {dangerMask, 0.7, 0.5},
	"minecraft:witch": {dangerMask, 0.6, 1.95}, "minecraft:slime": {dangerMask, 1, 1},
	"minecraft:magma_cube": {dangerMask, 1, 1}, "minecraft:phantom": {dangerMask, 0.9, 0.5},
	"minecraft:blaze": {dangerMask, 0.6, 1.8}, "minecraft:ghast": {dangerMask, 4, 4},
	"minecraft:guardian": {dangerMask, 0.9, 0.9}, "minecraft:elder_guardian": {dangerMask, 2, 2},
	"minecraft:shulker": {dangerMask, 1, 1}, "minecraft:enderman": {dangerMask, 0.6, 2.9},
	"minecraft:endermite": {dangerMask, 0.4, 0.3}, "minecraft:silverfish": {dangerMask, 0.4, 0.3},
	"minecraft:ravager": {dangerMask, 1.95, 2.2}, "minecraft:vindicator": {dangerMask, 0.6, 1.95},
	"minecraft:evoker": {dangerMask, 0.6, 1.95}, "minecraft:pillager": {dangerMask, 0.6, 1.95},
	"minecraft:vex": {dangerMask, 0.4, 0.8}, "minecraft:hoglin": {dangerMask, 1.4, 1.4},
	"minecraft:zoglin": {dangerMask, 1.4, 1.4}, "minecraft:piglin_brute": {dangerMask, 0.6, 1.95},
	"minecraft:warden": {dangerMask, 0.9, 2.9}, "minecraft:breeze": {dangerMask, 0.6, 1.8},
}

var foodItems = map[string]kindMask{
	"minecraft:apple": foodMask, "minecraft:bread": foodMask,
	"minecraft:beef": foodMask, "minecraft:cooked_beef": foodMask,
	"minecraft:porkchop": foodMask, "minecraft:cooked_porkchop": foodMask,
	"minecraft:chicken": foodMask, "minecraft:cooked_chicken": foodMask,
	"minecraft:mutton": foodMask, "minecraft:cooked_mutton": foodMask,
	"minecraft:cod": foodMask, "minecraft:cooked_cod": foodMask,
	"minecraft:salmon": foodMask, "minecraft:cooked_salmon": foodMask,
	"minecraft:potato": foodMask, "minecraft:baked_potato": foodMask,
	"minecraft:carrot": foodMask, "minecraft:beetroot": foodMask,
	"minecraft:cookie": foodMask, "minecraft:pumpkin_pie": foodMask,
	"minecraft:melon_slice": foodMask, "minecraft:golden_apple": foodMask,
	"minecraft:enchanted_golden_apple": foodMask, "minecraft:sweet_berries": foodMask,
	"minecraft:glow_berries": foodMask, "minecraft:rotten_flesh": foodMask,
	"minecraft:spider_eye": foodMask, "minecraft:chorus_fruit": foodMask,
	"minecraft:pumpkin": foodMask, "minecraft:melon": foodMask,
	"minecraft:cooked_rabbit": foodMask, "minecraft:rabbit": foodMask,
	"minecraft:pufferfish": foodMask, "minecraft:tropical_fish": foodMask,
	"minecraft:dried_kelp": foodMask, "minecraft:honey_bottle": foodMask,
	"minecraft:suspicious_stew": foodMask, "minecraft:beetroot_soup": foodMask,
	"minecraft:mushroom_stew": foodMask, "minecraft:rabbit_stew": foodMask,
}

var usefulItems = map[string]kindMask{
	"minecraft:stick": usefulMask, "minecraft:coal": usefulMask,
	"minecraft:charcoal": usefulMask, "minecraft:iron_ingot": usefulMask,
	"minecraft:raw_iron": usefulMask, "minecraft:diamond": usefulMask,
	"minecraft:flint": usefulMask, "minecraft:string": usefulMask,
	"minecraft:feather": usefulMask, "minecraft:leather": usefulMask,
	"minecraft:bone": usefulMask, "minecraft:gunpowder": usefulMask,
	"minecraft:ender_pearl": usefulMask, "minecraft:blaze_rod": usefulMask,
	"minecraft:wooden_pickaxe": usefulMask, "minecraft:stone_pickaxe": usefulMask,
	"minecraft:iron_pickaxe": usefulMask, "minecraft:golden_pickaxe": usefulMask,
	"minecraft:diamond_pickaxe": usefulMask, "minecraft:netherite_pickaxe": usefulMask,
	"minecraft:wooden_axe": usefulMask, "minecraft:stone_axe": usefulMask,
	"minecraft:iron_axe": usefulMask, "minecraft:golden_axe": usefulMask,
	"minecraft:diamond_axe": usefulMask, "minecraft:netherite_axe": usefulMask,
	"minecraft:wooden_shovel": usefulMask, "minecraft:stone_shovel": usefulMask,
	"minecraft:iron_shovel": usefulMask, "minecraft:golden_shovel": usefulMask,
	"minecraft:diamond_shovel": usefulMask, "minecraft:netherite_shovel": usefulMask,
	"minecraft:wooden_sword": usefulMask, "minecraft:stone_sword": usefulMask,
	"minecraft:iron_sword": usefulMask, "minecraft:golden_sword": usefulMask,
	"minecraft:diamond_sword": usefulMask, "minecraft:netherite_sword": usefulMask,
	"minecraft:bow": usefulMask, "minecraft:arrow": usefulMask,
	"minecraft:shield": usefulMask, "minecraft:torch": usefulMask,
	"minecraft:bucket": usefulMask, "minecraft:water_bucket": usefulMask,
	"minecraft:lava_bucket": usefulMask, "minecraft:shears": usefulMask,
	"minecraft:fishing_rod": usefulMask, "minecraft:compass": usefulMask,
}
