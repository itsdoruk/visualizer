package main

// Level definitions: rune legend
//   # brick  % stone  O pillar  T tech  B blood wall
//   D door   L locked door  X exit  . empty
//   H health  A ammo  K key  R armor  $ score  S shotgun
//   e grunt enemy  E brute  s scout
//   @ spawn

type LevelDef struct {
	Name  string
	Rows  []string
	Intro string
}

func levelCatacombs() LevelDef {
	return LevelDef{
		Name:  "CATACOMBS",
		Intro: "Clear the catacombs. Find the exit. Don't die.",
		Rows: []string{
			"################################",
			"#@....#....H....#........#...A.#",
			"#.###.#.######.#.####....#.###.#",
			"#.#...#.#....#.#....#....D...#.#",
			"#.#.###.#.##.#.####.#.######.#.#",
			"#.#.....#.#..#......#......#.#.#",
			"#.#####.#.#.##########.##..#.#.#",
			"#...e...#.#........A...#...#H#.#",
			"###D#####.#.######.#####.#.#.#.#",
			"#...#.....#.#....#.....#.#.#.#.#",
			"#.#.#.#####.#.##.#####.#.#...#.#",
			"#.#.#...e...#.#......#.#.#####.#",
			"#.#.#########.#.####.#.#.......#",
			"#.#...........#.#..#.#.#######.#",
			"#.#############.#..#.D.....$...#",
			"#.......K.......#..#.#######.###",
			"#.###############..#.#.....e...#",
			"#.#...............e#.#.#######.#",
			"#.#.################.#.#.....#.#",
			"#.#........s.........#.#.###.#.#",
			"#.##################.#.#.#H#.#.#",
			"#..A....#......#.....#.#.#.#.#.#",
			"#######.#.####.#.#####.#.#.#.#.#",
			"#.....#.#.#..#.#.....#.#.#...#.#",
			"#.###.#.#.#..#.#####.#.#.#####.#",
			"#.#e..#.#.#..D.......#.#.......#",
			"#.#.###.#.#.##########.#######.#",
			"#.#...R.#.#..........#.......X.#",
			"#.#####.#.##########.#########L#",
			"#...H...#............#....S....#",
			"#.......##############.........#",
			"################################",
		},
	}
}

func levelFoundry() LevelDef {
	return LevelDef{
		Name:  "FOUNDRY",
		Intro: "Heat, steel, and worse things. Reach the lift.",
		Rows: []string{
			"%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%",
			"%@..T..........................%",
			"%.%%%%%%.%%%%%%.%%%%%%.%%%%%%..%",
			"%....e.%......%......%......%A.%",
			"%%%%%.%.%%%%%.%.%%%%%.%.%%%%%.%%",
			"%...%.%....H.%.......%....e....%",
			"%.%.%.%%%%%%.%%%%%%%%%.%%%%%%%.%",
			"%.%.%.................%........%",
			"%.%.%%%%%%%%%%D%%%%%%%%%%%%%%%%%",
			"%.%....E...........s...........%",
			"%.%.%%%%%%%%%%%%%%%%%%%%%%.%%%%%",
			"%.%......................%.%...%",
			"%.%%%%%%%%%%%%%%%%%%%%%%.%.%.%.%",
			"%..A....K..............%.%.%.%.%",
			"%%%%%%%%%%.%%%%%%%%%%%%%D%.%.%.%",
			"%........%.%...........%.%.%.%.%",
			"%.%%%%%%.%.%.%%%%%%%%%.%.%.%.%.%",
			"%.%....%.%.%.%...E...%.%.%.%.%.%",
			"%.%.%%.%.%.%.%.%%%%%.%.%.%.%.%.%",
			"%.%.%%.%.%.%.%.....%...%.%.H.%.%",
			"%.%.%%.%.%.%.%%%%%.%%%%%.%.%.%.%",
			"%.%....%.%.%...............%.%.%",
			"%.%%%%%%.%.%%%%%%%%%%%%%%%%%.%.%",
			"%..s....%.%........R...........%",
			"%%%%%%%%.%.%%%%%%%%%%%%%%%%%%%.%",
			"%......%.%................$....%",
			"%.%%%%.%.%%%%%%%%%%%%%%%%%%%%%.%",
			"%.%..%.%...........e...........%",
			"%.%..%.%%%%%%%%%%%%%%%%%%%%%%%.%",
			"%.%..D.................S.....X.%",
			"%....%%%%%%%%%%%%%%%%%%%%%%%%%.%",
			"%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%%",
		},
	}
}

func levelSpire() LevelDef {
	return LevelDef{
		Name:  "SPIRE",
		Intro: "The top. Everything left wants you dead.",
		Rows: []string{
			"################################",
			"#@.............................#",
			"#.############################.#",
			"#.#..........................#.#",
			"#.#.########################.#.#",
			"#.#.#........E........E....#.#.#",
			"#.#.#.##################.#.#.#.#",
			"#.#.#.#....s......s....#.#.#.#.#",
			"#.#.#.#.##############.#.#.#.#.#",
			"#.#.#.#.#....HH....AA#.#.#.#.#.#",
			"#.#.#.#.#.##########.#.#.#.#.#.#",
			"#.#.#.#.#.#...KK...#.#.#.#.#.#.#",
			"#.#.#.#.#.#.######.#.#.#.#.#.#.#",
			"#.#.#.#.#.#.#..E.#.#.#.#.#.#.#.#",
			"#.#.#.#.#.#.#.##.#.#.#.#.#.#.#.#",
			"#.#...#.#.#.#....#.#.#.#...#.#.#",
			"#.###.#.#.#.######.#.#.#####.#.#",
			"#..e..#.#.#........#.#.......#.#",
			"#####.#.#.##########.#########.#",
			"#.....#.#......................#",
			"#.#####.########################",
			"#.#...D......................A.#",
			"#.#.##########################.#",
			"#.#.#........E.....E.........#.#",
			"#.#.#.######################.#.#",
			"#.#.#.#.........S..........#.#.#",
			"#.#.#.#.##################.#.#.#",
			"#.#.#.#.#......$$........#.#.#.#",
			"#.#...#.L.##############.#...#.#",
			"#.#####.#................#####.#",
			"#.......##################....X#",
			"################################",
		},
	}
}

func buildWorld(def LevelDef) (World, []Enemy) {
	h := len(def.Rows)
	w := 0
	for _, row := range def.Rows {
		if len(row) > w {
			w = len(row)
		}
	}
	cells := make([][]int, h)
	var doors []Door
	var pickups []Pickup
	var enemies []Enemy
	spawnX, spawnY, spawnA := 1.5, 1.5, 0.0

	for y := 0; y < h; y++ {
		cells[y] = make([]int, w)
		row := def.Rows[y]
		for x := 0; x < w; x++ {
			ch := byte('.')
			if x < len(row) {
				ch = row[x]
			}
			switch ch {
			case '#':
				cells[y][x] = TileBrick
			case '%':
				cells[y][x] = TileStone
			case 'O':
				cells[y][x] = TilePillar
			case 'T':
				cells[y][x] = TileTech
			case 'B':
				cells[y][x] = TileBlood
			case 'D':
				cells[y][x] = TileDoor
				doors = append(doors, Door{X: x, Y: y, Speed: 1.8})
			case 'L':
				cells[y][x] = TileLocked
				doors = append(doors, Door{X: x, Y: y, Speed: 1.8, Locked: true})
			case 'X':
				cells[y][x] = TileExit
			case '@':
				cells[y][x] = TileEmpty
				spawnX, spawnY = float64(x)+0.5, float64(y)+0.5
			case 'H':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupHealth, Alive: true, Value: 25})
			case 'A':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupAmmo, Alive: true, Value: 12})
			case 'K':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupKey, Alive: true, Value: 1})
			case 'R':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupArmor, Alive: true, Value: 25})
			case '$':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupScore, Alive: true, Value: 100})
			case 'S':
				pickups = append(pickups, Pickup{X: float64(x) + 0.5, Y: float64(y) + 0.5, Kind: PickupShotgun, Alive: true, Value: 1})
			case 'e':
				enemies = append(enemies, newEnemy(float64(x)+0.5, float64(y)+0.5, EnemyGrunt))
			case 'E':
				enemies = append(enemies, newEnemy(float64(x)+0.5, float64(y)+0.5, EnemyBrute))
			case 's':
				enemies = append(enemies, newEnemy(float64(x)+0.5, float64(y)+0.5, EnemyScout))
			default:
				cells[y][x] = TileEmpty
			}
		}
	}

	return World{
		Width: w, Height: h, Cells: cells, Doors: doors, Pickups: pickups,
		Name: def.Name, SpawnX: spawnX, SpawnY: spawnY, SpawnAngle: spawnA,
	}, enemies
}
