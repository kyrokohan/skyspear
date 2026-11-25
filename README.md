# Skyspear

[![ci](https://github.com/usrgames/skyspear/actions/workflows/ci.yml/badge.svg)](https://github.com/usrgames/skyspear/actions/workflows/ci.yml)

A block-building game of a prehistoric lost world, in the terminal, built on [glonk](https://glonk.dev). You are a cave person among dinosaurs, fire mountains and falling stars, and you begin with nothing. Each night a comet grows among the stars, and on the twelfth it arrives. Make fire, hunt or hide, paint what you have met, and win the trust of a camp until its people come to live at your fire.

This repository is where Skyspear is made. What a player reads, its rules with pictures, is the README of its public release repository, [usrgames/skyspear.6](https://github.com/usrgames/skyspear.6), beside its releases. [The design](docs/design.md) is how the game was planned. Until now it was called gocraft, and the game as it was then is tagged `v0.1.0`.

## Build

With Go 1.27.2 or newer, in this folder: `go run .` to play, or `go install .`. The pictures and the sounds are built into the program, so it runs from any folder. Players get the game from its public release repository, `usrgames/skyspear.6`, not from here.

The manual page is [`man/skyspear.6`](man/skyspear.6): `man ./man/skyspear.6` reads it.

## How it is drawn

Two things draw into one frame, and glonk holds them together.

- **The blocks are rays.** Every pixel of glonk's half-block `Canvas` sends a ray through the grid of blocks and takes the color of the tile it lands on. That is quick, it lets a far block be drawn from a smaller copy of its tile so that it does not flicker, and it does water exactly: you see the bottom through it. A plant is two pictures that cross in its cell, and a fur bed one picture lying flat in its cell; the rays meet those too. The rays are the ones `Camera.RayPixels` gives, they end at the camera's `Far`, they fade by `Fog.Apply`, and they store glonk's depth with `Canvas.SetDepth`.
- **Soft shadows where blocks meet.** A face is darker toward the solid blocks beside the cell in front of it, and darkest in a corner shut on both sides. The shade is worked out at the four corners of a face, once for all the pixels on it, and blended across it; it fades out between 24 and 32 blocks away, where it can no longer be seen.
- **The things are glonk meshes.** The clouds are see-through slabs (`Material.Opacity`), a beast is a list of boxes with its picture on their faces (`Material.Texture`): six for a mossback and for a nipper and ten for a bugler, whose young are the same boxes made half the size, and twelve for a quickclaw, four of them eyes with no picture that are drawn lit in full where it is dark, a thing on the ground is a small turning cube with its block's tiles, and the bits that fly from a block you break are tiny cubes of the same. glonk lights them, fades them by the same fog, and hides them behind any block that is nearer, through the depth the rays stored. Under water that depth is the ground's, so a thing in a pool is drawn whole: the block renderer keeps the pixels it saw water in, and after the beasts are drawn lays the water's color over each of those that has changed and lies deeper than the top of the water. A ray goes ten blocks into water and no farther, and twenty from an eye that is under it: by then the water hides everything, so a view over deep sea costs what a view over land does. The outline round the block you aim at is a cube's edges drawn with `DrawOnSurfacePixels`, and the cracks on a block you dig are drawn by the rays, from a picture of cracks that grow out from the middle. So are paintings: a picture is a mask of how much paint each pixel has, drawn at the start, twice as fine as a tile and with smaller copies for faces far off: the hand, the spiral and the comet by code, and each beast by drawing its own boxes side on, far off, into a small canvas. A ray looks for one only on a face of rock, and only when there are paintings; a view that is all painted faces takes 0.2 ms more. What you hold is drawn last, with a camera of its own, low on the right: a block as a small block, and a tool as its picture on a plate whose holes are `Material.Texture` holes. It is drawn so near that its depth is less than any block's can be, so it never sinks into a wall.
- **Your body is glonk meshes too, and the camera steps back to see it.** A cave person is six boxes with a picture on their faces: a head that tips with your view, a trunk, and arms and legs that swing as you walk. From behind, the camera sits four blocks back from a point at your right shoulder, along the way you look, so your body does not hide what you aim at. A ray from that point stops the camera short of the first solid block, so it never looks through a wall, and with less than a block of room behind you the eyes see instead. What you aim at is what the crosshair or the pointer shows: the camera's ray, begun where it passes you, so nothing behind your back is aimed at and your reach stays your body's. The people of the camps are the same six boxes, in looks of their own, and a seated one sits on the ground. What a person shows is drawn over their head: an item's picture on a pale ground, with how many in small figures, or a red hand for thanks, put at the place over the head by `ProjectPixels` and drawn with `DrawScaledDepth` at that depth, so a wall in front of them hides it.
- **Light is worked out once, not per pixel.** Each cell holds a level from 0 to 15 of light from the sky and one of light from fires, torches and glowing crystal, and a face is drawn as bright as the cell in front of it. The hour then says how bright and what color each level looks: white by day, warm at sunset, dim blue by night, and always warm by a torch. The creatures are lit by the cell they stand in, and the clouds by the hour.

On one core of an Apple M5 Pro, at 240 by 134 pixels, the blocks take 2.5 to 4 ms, the clouds 0.3 ms, twelve mossbacks 0.1 ms and thirty beasts of both kinds 0.3 ms; a whole frame with the HUD 5 ms. The soft shadows add under 0.2 ms. At 400 by 110 cells a frame takes 13 ms, well inside the 33 ms of a frame at 30 a second, so the rays run on one core.

## A world with no end

The rays look up millions of blocks a frame, so a block has to be one index into one list. The world is therefore not a map of pieces: only the part round you is held, in a window of 256 by 256 columns that slides with you. A block at `x, z` lives at `x & 255, z & 255`, so the list wraps round and nothing is copied when the window moves.

The world is made a chunk at a time, 16 by 16 columns and 128 high, each from the seed and its place alone. So a chunk is the same whenever it is made, a tree on the line between two chunks is built half by each, and only the chunks you changed need saving. A chunk takes 0.2 ms to make and they come in two a frame, the nearest first, which keeps ahead of flying flat out. The widest tree, a redwood, reaches five blocks from its foot, so a chunk looks that far outside itself for trees.

Four slow noises say how high the land stands, how rough it is, how warm and how wet, and from those each column is sea, shore, prairie, jungle, highland, badlands, steppe, crags or swamp. The swamp is not a height the land happens to have: where the country is wet enough and stands low enough, its ground is drawn down to just over the sea, the more the farther inside both, so that the land round a swamp comes down to it and does not end in a cliff. Caves and ores come from noise in three dimensions, worked out on a coarse grid that is the same for the whole world.

A thing bigger than a chunk cannot be built by one. So the ground is also cut into squares of 160 blocks, and the seed gives each square one landmark or none, well inside it. A chunk asks only about the squares it lies in and builds its part from the seed alone. A tar pit is such a landmark too, in some squares of the swamp and the badlands that hold no skeleton. The first landmark is a great skeleton: a skull, ribs that stand as arches you can walk under, and a tail. Most lie in the badlands and a few on the prairie. The second is a tree that lightning struck, in seven of ten of the squares of dry land that hold no skeleton: so the game can ask the seed where the fires near you are, and let them smoke, without looking through the blocks for them.

![A cave person with a pick, seen from behind, before the skeleton of a great beast](docs/skeleton.png)

A fire mountain is far bigger than any landmark, so it is not put down on the land: it is part of the land. The squares of a coarser grid, 1,600 blocks wide, hold one each, and the function that says how high the ground of a column is adds the mountain's cone to it, and its crater. So a chunk on the mountain is made from the seed and its place alone, as every chunk is, and it costs a chunk off the mountain nothing that can be measured: 0.190 ms before and after. Its hot springs and its lava tube are placed by the seed from the mountain's own place, so a chunk builds its part of each as it builds its part of the cone. A geyser spouts by the clock of the world, each at its own moment of a round of 30 seconds, so nothing of it is in a save. An eruption is by the seed and the clock too: the seed gives a mountain the days between one eruption and the next, so a world saved half way through one goes on with it when it is opened. A burning rock is one more row of the table of thrown things, with its own landing. All a save holds of an eruption is the fires the rocks left, each with the seconds it still burns.

A falling star is by the seed too: the seed says of each night whether one falls and at what part of the night. It is one more row of the table of thrown things, but the sky draws it and not the land: where the fireball is, and where the end of its tail is, are given to the sky as two ways from the eye, as the smoke of a mountain is. Shooting stars are worked out by the sky from the clock alone. What a save keeps is what burns for a time and then changes, as the fires of an eruption do: each fire of a crater, which goes out, and its core, which goes dark.

The comet is one number, how near it is, which the game works out from the day and gives the sky: so nothing of it is in a save. The sky fixes it among the stars, on the line from the point they turn about to the top of the sky at midnight, and draws its head and its tail from that number. How many shooting stars there are is worked out once for each night, as the sky finds which streak is in it from the clock and that number, and a number that changed through the night would make them jump.

The Great Fall is by the clock too: it begins a minute and a half before the midnight the comet arrives, and how far it has got is the day and nothing else. So a world saved in the middle of it goes on with it when it is opened, one opened after it does not see it twice, and a save holds no word of it. Its stars are the lone star of other nights, let fall every two seconds. The sky shows up to four fireballs at once. The white of the Skyspear's own strike is laid over the whole picture, as the red of a hurt is.

The winter is by the clock as well: four days from the strike. Its frost is one number given to the block renderer, which draws the top of a block paler where the cell over it has the full light of the sky. So the world is not touched, a save is no bigger, and in spring the ground is as it was. Warmth is kept in a save as what has been lost of it, so an older save, which says nothing, is whole. Thin herds are the table's own numbers halved, rounded up, and never fewer than go together, and a bold hunter is one that is asked how bright a fire is where it stands, and not how bright the day.

![A jungle of tree ferns under tall trees, with flowers](docs/jungle.png)

![Redwoods, umbrella pines and gold fan-leaf trees in the highland](docs/highland.png)

## Light

Light from the sky falls straight down to the first block that stops it, dimmed a level by each leaf or water block on the way. From there light, and the light of a torch, loses a level for each step it takes, so it spreads under an overhang, round a corner and down a shaft, and is gone 15 steps from where it was full. The torch in your hand is one more light, in the cell your head is in, and the light round it is worked out again when you step into another cell, which costs a quarter of a millisecond. This is worked out by a flood fill over the window, which holds one byte of light beside each block:

- **When a chunk comes in**, its own light spreads into the chunks beside it and theirs into it. Light only goes up then, so the order chunks come in does not matter. It takes 0.05 ms beside the 0.2 ms of making the chunk.
- **When you change a block**, the light is worked out again in the box round it that the change can reach: 14 blocks every way, and down the column under it, whose sky it may open or shut. It takes 0.2 ms.
- Light is not saved. It is worked out again from the blocks when the world loads.

Tests check the light against a plain, slow flood fill: in chunks of jumbled blocks that come in in any order, after random changes, and across the edges of chunks.

glonk also runs the loop and the terminal, reads the keys, the mouse and what is typed or pasted for a name (`Input.Text`, `Input.Paste`), draws the title picture (`bitmap`), the menus, the HUD and the health and food bars (`widget`), puts the pictures of the hotbar and the bag down over their panels (`Canvas.ComposeRect`), reports the frame numbers (`Stats`), draws the `-shot` picture (`FrameBuffer.Image`), and runs every test without a terminal.

## Sound

Every sound is heard from where it is made: quieter the farther it is, gone at 24 blocks, and louder in the ear on its side. A bugler's voice carries three times as far, so you hear a herd before you see it. Your steps sound as the ground you walk on, and digging, breaking and placing as the block, in seven kinds: earth, stone, sand, wood, plants, glass and snow. You hear water you fall into, what you pick up or make, being hurt and eating; mossbacks to themselves and when hit, the long horn of a bugler and the two blasts of its alarm, the chirp of a nipper, the low growl of a quickclaw and the screech it gives when it has seen you, the grunt of a giant at its feed, the bellow of a shieldbrow and the rattle of a thornback's plates, the long low drone of a cloudgrazer and the thud of a giant's step, the rumble of the dread's breath and its roar, the fire of a hearth, of a struck tree or of a camp, the rush of a geyser, the rumble of a fire mountain that is about to erupt and the thud of each rock it throws, the boom of a star that struck, the trumpet of a snowtusk, the howl of a pack and the snarl of a daggercat, the whirr of a rattlewing, the hiss of a sunback or a sailjaw, the moan of a lakeneck over the water, the cry of a galewing from high up and the clatter of a stiltwing's beak, and water dripping in caves. At night, where two or more people sit round a fire, at a camp or at yours, one drums and one plays a bone flute: a low and a high drum and five notes of one scale, the game's only music. Each fire has a tune of its own from the seed, at its own pace, and each night up to two of its notes and two of its drums change. Under all of it the wind blows as much as the sky reaches you, and fades into the low air of a cave where it does not.

A small mixer of the game's own plays up to 24 sounds at once, each a little higher or lower at random so that steps do not sound the same, but for the drums and the flute, which keep in tune, bends the loudest moments so that many at once do not crack, and brings the wind and the cave air up and down slowly. [oto](https://github.com/ebitengine/oto) v3.5.1 plays what it makes, with no C compiler needed on macOS, Linux or Windows. With no sound device the game plays on in silence and the title says why. On Linux oto plays through PulseAudio, which PipeWire also serves.

The sounds are made by code too, as WAV files in `internal/assets/sound`, so each can be listened to on its own:

```
make assets                                   # make them again, with the pictures
afplay internal/assets/sound/step-wood.wav    # listen to one, on a Mac
```

## Pictures

`internal/assets/img` holds the 25 pictures the game uses: a strip of 150 tiles (the blocks', the cracks', and the pictures of the things that are not blocks: tools, blades, bars, food and the rest), the title, the tiles of each of the 22 kinds of beast, and the cave person's seven in each of sixteen looks. All are drawn by `cmd/genassets` from a fixed hash, so they come out the same every time:

```
make assets                                   # draw them again
go run ./cmd/genassets -preview sheet.png     # and an enlarged sheet to look at
```

A test fails if the pictures in the repo are not what the generator draws.

## Development

```
make check    # formatting, vet, and tests; RACE=-race adds the race detector
make bench    # the time to draw the blocks, the clouds, the beasts and a whole frame
make page     # the game for a web page, into dist
make media    # the recording for the game's page on the site, into dist/media
```

The race detector needs cgo. CI runs every test with it on Linux for each push to `main`, and on a pull request only on the code that runs goroutines. [CONTRIBUTING](CONTRIBUTING.md) says how issues and pull requests are made.

Releases are built by the workflow every usr.games repository shares: a tag `v*` builds one here and hands it over, unsigned, to the public release repository `usrgames/skyspear.6`, which signs and publishes it. A change to the rules a player reads goes into that repository's README, with the release that ships it.

| Package | Purpose |
|---|---|
| `internal/world` | the blocks round the player in a sliding window and their light, the land a seed makes, rays through the grid, items, saved worlds |
| `internal/render` | the blocks drawn by rays into a glonk `Canvas`, the sky at each hour, and the clouds, beasts, cave people and things on the ground drawn into it as glonk meshes |
| `internal/game` | the game glonk runs: the player and its body, the view from behind it, the table of beasts and how each kind lives, digging and building, what is carried and what is made from it, the mouse, the HUD, the bag, the list of worlds, the settings, the title and pause menus, and what makes a sound when |
| `internal/sound` | the names of the sounds, the mixer that places each in the world, and the speaker that plays it with oto |
| `internal/assets` | the pictures and the sounds, read once at start-up, each block tile in five sizes |
| `internal/tile` | the names of the tiles in the strip |
| `cmd/genassets` | draws the pictures and makes the sounds |
| `cmd/media` | plays a few seconds by a camp at dusk and saves them as the game's recording |

Skyspear uses glonk v0.16.0, and oto v3.5.1 for sound.

## Not in yet

Each line is an open issue, to be built later.

- Water that flows.
- Lava that flows.
- Shadows that lean with the sun: its light falls straight down.
- Soft shadows from leaves and glass: only blocks that let no light through cast them.
- Torches on walls: a torch stands on the ground, as a plant does.
- Fire that spreads.
- A torch that goes out in water.
- Ash that falls and lies on the ground after an eruption.
- Snow that falls and lies as a thin layer: the steppe's ground is snow blocks, and the Long Winter whitens the ground in paint only.
- Ice on the sea in the Long Winter.
- Eruption rocks where the world is not loaded: a rock comes down only within about 100 blocks of you, so what you were too far off to see left nothing.
- A beast that digs or climbs out of a pit. The dread in one is let go when its time is up, as anywhere.
- A giant's tail that reaches a spear: it strikes a little past its tip, but a thornback or a boulderback can still be speared from beyond it at no risk.
- Beasts that throw, and thrown things that hit you: only the player throws, and only an eruption's burning rocks hit you.
- Beasts that fear a fire as such: quickclaws and howlers keep out of its light, a daggercat waits outside it, the dread keeps off a big one, and the rest pay it no heed.
- A shieldbrow's charge that shakes the ground.
- A tame mossback that carries things: it only follows.
- Riding a mossback, a cloudgrazer or the dread.
- A saddle, and packs on a mount.
- Telling a beast to stay.
- Tame beasts that breed.
- A galewing that climbs with you, or takes you from flat ground.
- A galewing that flies to you when it takes you: it is put over you at once.
- A rider's legs that show on a broad back.
- A use for crystal, tusks and amber other than trade: camps want them, and nothing is made of them.
- Clothes other than the cloak, and a place to wear them.
- A raft, and fish to eat.
- A view of your body from the front, and its own way of standing when it swims or flies.
- A smaller body when you crouch: it is drawn lower, but takes as much room as when you stand.
- A view that follows the mouse without a button held.
- The I screen in a small terminal: it needs 41 rows in creative, and 21 rows and 89 columns in survival; a hearth needs 25 rows, and a clay pot 29.
- A clay pot or a hearth that opens in creative, where every block is at hand.
- Renaming a world, or making a copy of one.
- Sounds that echo in a cave or are muffled behind a wall.
- A painting bigger than one face.
- A way to wash or scrape a painting off, other than breaking its block.
- Two colors in one painting, or paints mixed.
- Paint on wood, hide or anything but rock.
- A painting's card that grows with what you have done to the beast.
- Beasts that hunt, hurt or kill people: beasts let people be, even the guards who fight them.
- Camps that move, grow, fight each other or raid you.
- A person who says more than one picture at a time.
- People who sleep in beds or huts, have children, or build.
- Hunting and fishing as jobs.
- A flute you play yourself.
- Paintings at the camps that teach you what they know.
- Bushes that grow berries again: a bush you or a gatherer picks is gone.
- People who find their way round what is in it: they steer as beasts do, and a guard who cannot reach a beast keeps trying.
- A guard's spear that wears out.
- A knapper who works obsidian or sky iron.

## License

All rights reserved by KOHANTIC LLC: see [LICENSE](LICENSE). v1.0.0 and every version before it were released under the MIT License, and stay under it. [NOTICES](NOTICES) holds the licenses of Go and of the modules the game is built from, which ship inside it. A test fails when the game is built from a module it does not name.
