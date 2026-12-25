import { GameObjects, Scene, Types } from "phaser";
import { UTILS } from "../../utils/UTILS";
import { GridHandler } from "../../utils/gridHandler";
import { Link } from "../../link/link";

export class FirstPage extends Scene {
    private cursors: Types.Input.Keyboard.CursorKeys;

    private HUD_cam!: Phaser.Cameras.Scene2D.Camera;
    private text!: GameObjects.Text;
    private START_TIME: number;

    private debugGfx!: GameObjects.Graphics;
    private activeCellGfx!: GameObjects.Graphics;
    private hudContainer!: GameObjects.Container;
    private isHUDVisible: boolean = true;

    private shader!: GameObjects.Shader;
    private backgroundShader!: GameObjects.Shader;
    private cellShader!: GameObjects.Shader;


    private updatingTextures = false;
    private cellTexture_0!: Phaser.Textures.CanvasTexture;
    private tmpImage_0: ImageData;
    /*
    private cellTexture_1!: Phaser.Textures.CanvasTexture;
    private tmpImage_1: ImageData;
    private cellTexture_2!: Phaser.Textures.CanvasTexture;
    private tmpImage_2: ImageData;
    private cellTexture_3!: Phaser.Textures.CanvasTexture;
    private tmpImage_3: ImageData;
    private cellTexture_4!: Phaser.Textures.CanvasTexture;
    private tmpImage_4: ImageData;
    private cellTexture_5!: Phaser.Textures.CanvasTexture;
    private tmpImage_5: ImageData;
    */


    private visibleArea?: { x: number, y: number, width: number, height: number };

    private activeCell = new Phaser.Math.Vector2();
    private zoomSeeking: boolean = false;
    private cellLevel: number = 0;

    button_pressed: boolean = false;
    private rejectionTimer: number = 0;
    private isPlaying: boolean = false;

    game_size_exp = 6;

    game_size: number;
    grid_0!: Uint32Array;
    /*
    grid_1!: Uint32Array;
    grid_2!: Uint32Array;
    grid_3!: Uint32Array;
    grid_4!: Uint32Array;
    grid_5!: Uint32Array;
    */

    grids!: Array<Uint32Array>;

    //   3rd party sources
    link_1!: Link;
    // the active link
    private link!: Link;
    // Add UI element for disconnect warning
    private disconnectWarning!: Phaser.GameObjects.Container;

    constructor() {
        super("FirstPage");
        this.START_TIME = Date.now();
    }

    init(data: { link_1: Link }) {
        this.link_1 = data.link_1;
        this.link = this.link_1;
    }

    private unpackResponse(response: { cells: Uint8Array, frustum: { x: number, y: number, width: number, height: number } }): Uint8Array {
        const totalCells = response.frustum.width * response.frustum.height;
        const unpackedCells = new Uint8Array(totalCells);
        const packedData = response.cells;

        let cellIndex = 0;

        // 1. Process the bulk of the data (Full Quadruplets)
        // We iterate through the packed bytes. Each byte contains 4 cells.
        const fullBytes = Math.floor(totalCells / 4);

        for (let i = 0; i < fullBytes; i++) {
            const byte = packedData[i];

            // Manually unrolling the 4 cells for pipelining/speed
            // Masking with 0b11 (3) to get the 2-bit value
            unpackedCells[cellIndex++] = (byte >> 0) & 3;
            unpackedCells[cellIndex++] = (byte >> 2) & 3;
            unpackedCells[cellIndex++] = (byte >> 4) & 3;
            unpackedCells[cellIndex++] = (byte >> 6) & 3;
        }

        // 2. Handle leftover cells (Remainder)
        // If totalCells % 4 != 0, there is one last byte in response.cells 
        // that is only partially filled.
        if (cellIndex < totalCells) {
            const lastByte = packedData[fullBytes];
            let shift = 0;
            while (cellIndex < totalCells) {
                unpackedCells[cellIndex++] = (lastByte >> shift) & 3;
                shift += 2;
            }
        }

        return unpackedCells;
    }

    // an area is taken once a single team owns all of its cells
    private isAreaTaken(x: number, y: number, size: number): boolean {
        const owner = this.grid_0[y * 729 + x];
        if (owner === 0) return false;
        for (let i = 0; i < size; i++) {
            for (let j = 0; j < size; j++) {
                if (this.grid_0[(y + i) * 729 + (x + j)] !== owner) return false;
            }
        }
        return true;
    }

    private async CopyGridToTexture() {

        // to prevent two update attempts at the same time;
        if (this.updatingTextures) {
            return;
        }
        this.updatingTextures = true;


        if (this.visibleArea == undefined) {
            console.log("empty frustum!");
            this.updatingTextures = false;
            return;
        };

        let clippedFrustum = { x: this.visibleArea.x, y: this.visibleArea.y, width: -this.visibleArea.width, height: -this.visibleArea.height };

        let packed_update_section;
        try {
            packed_update_section = await this.link.getUpdatedGrid(clippedFrustum);
            if (!packed_update_section || !packed_update_section.cells) {
                throw new Error("Invalid response");
            }
            if (this.disconnectWarning && this.disconnectWarning.visible) {
                this.disconnectWarning.setVisible(false);
            }
        } catch (e) {
            if (this.disconnectWarning) {
                this.disconnectWarning.setVisible(true);
            }
            this.updatingTextures = false;
            return;
        }

        const update_section = this.unpackResponse(packed_update_section);
        const frustum = packed_update_section?.frustum;
        if (update_section == undefined) {
            console.log("FAILED TO UPDATE!");
            this.updatingTextures = false;
            return;
        }

        const resp_idx = (x: number, y: number) => (y * clippedFrustum.width + x);
        const world_idx = (x: number, y: number) => (y + clippedFrustum.y) * 729 + (x + clippedFrustum.x);

        for (let i = 0; i < frustum.height; i++) {
            for (let j = 0; j < frustum.width; j++) {
                const newCell = update_section[resp_idx(j, i)];
                let color: number = 0;
                if (newCell == 1) {
                    color = 0XE00000FF; // Red
                } else if (newCell == 2) {
                    color = 0XE0FF0000; // Blue
                } else if (newCell == 3) {
                    color = 0XE0888888; // Gray for Tie
                }

                this.grid_0[world_idx(j, i)] = color;
            }
        }

        const ctx_0 = this.cellTexture_0.context;
        ctx_0.putImageData(this.tmpImage_0, 0, 0);
        this.cellTexture_0.refresh();

        this.updatingTextures = false;
    }

    preload() {
        this.load.image("bg", "/assets/bg.png");
        this.load.image("grid", "/assets/gridTexture.png");
        this.load.image("zoom-in", "/assets/dinkie-icons--zoom-in.svg");
        this.load.image("zoom-out", "/assets/dinkie-icons--zoom-out.svg");
        this.load.glsl('bundle', '/assets/example.glsl.js');

        this.game_size = 3 ** this.game_size_exp;
        console.log(`created game with side length: ${this.game_size}`);
        console.log(`preload() done at: ${Date.now() - this.START_TIME}`);
    }

    create() {
        const { width, height } = this.scale;

        this.cursors = this.input.keyboard!.createCursorKeys();

        this.HUD_cam = this.cameras.add(0, 0, this.scale.width, this.scale.height);
        this.HUD_cam.ignore(this.children.list);

        this.cellTexture_0 = this.textures.createCanvas('cellTexture_0', 729, 729)!;
        const tex_0 = this.textures.get('cellTexture_0');
        tex_0.setFilter(Phaser.Textures.NEAREST);
        this.tmpImage_0 = this.cellTexture_0.context.createImageData(729, 729);
        this.grid_0 = new Uint32Array(this.tmpImage_0.data.buffer);
        this.grids = [this.grid_0];

        // ! SHADERS
        const background = this.add.renderTexture(0, 0, this.scale.width, this.scale.height)
            .setOrigin(0, 0)
            .setScrollFactor(0);
        this.backgroundShader = this.add.shader('BG', 0, 0, this.scale.width, this.scale.height)
            .setOrigin(0, 0)
            .setScrollFactor(0);
        const bg_mask = this.backgroundShader.createBitmapMask();
        background.setMask(bg_mask);

        const cells = this.add.renderTexture(0, 0, this.scale.width, this.scale.height)
            .setOrigin(0, 0)
            .setScrollFactor(0);
        this.cellShader = this.add.shader('CELLS', 0, 0, this.scale.width, this.scale.height,
            [
                'cellTexture_0',
            ])
            .setOrigin(0, 0)
            .setScrollFactor(0);
        const cells_mask = this.cellShader.createBitmapMask();
        cells.setMask(cells_mask);

        const grid = this.add.renderTexture(0, 0, this.scale.width, this.scale.height)
            .setOrigin(0, 0)
            .setScrollFactor(0);
        this.shader = this.add.shader('Grid', 0, 0, this.scale.width, this.scale.height)
            .setOrigin(0, 0)
            .setScrollFactor(0);
        const grid_mask = this.shader.createBitmapMask();
        grid.setMask(grid_mask);
        // ! END OF SHADERS

        this.debugGfx = this.add.graphics();
        this.activeCellGfx = this.add.graphics().setDepth(101);

        const hudGroup = this.add.group();

        // --- STRATEGIC HUD ---
        this.hudContainer = this.add.container(20, 20);

        const hudBg = this.add.rectangle(0, 0, 250, 240, 0x0f172a, 0.7)
            .setOrigin(0, 0);
        hudBg.setStrokeStyle(2, 0x00c3ff, 0.5);
        hudBg.setInteractive({ cursor: 'pointer' });

        this.text = this.add.text(15, 15, '', {
            fontSize: '14px',
            fontFamily: 'monospace',
            color: '#00c3ff',
            lineSpacing: 8
        }).setOrigin(0, 0);

        this.hudContainer.add([hudBg, this.text]);
        this.hudContainer.setScrollFactor(0);

        // --- DISCONNECT WARNING ---
        this.disconnectWarning = this.add.container(width / 2, 40).setDepth(9999).setScrollFactor(0);
        const warningBg = this.add.rectangle(0, 0, 300, 40, 0xff0000, 0.8).setOrigin(0.5);
        warningBg.setStrokeStyle(2, 0xffffff, 1);
        const warningText = this.add.text(0, 0, 'انقطع الاتصال بالخادم', {
            fontSize: '18px',
            fontFamily: 'monospace',
            color: '#ffffff',
            fontStyle: 'bold'
        }).setOrigin(0.5);
        this.disconnectWarning.add([warningBg, warningText]);
        this.disconnectWarning.setVisible(false);

        // Toggle on Click
        hudBg.on('pointerup', () => {
            this.button_pressed = true;
            this.input.stopPropagation();

            this.isHUDVisible = !this.isHUDVisible;
            this.text.setVisible(this.isHUDVisible);
            this.hudContainer.setAlpha(this.isHUDVisible ? 1 : 0.3);
            this.debugGfx.setVisible(this.isHUDVisible);
        });

        // Toggle key removed for touch-first design (H key removed)

        const btnSize = 60;
        const btnX = width - btnSize / 2 - 20;

        const UpBg = this.add.circle(btnX, height - 120, btnSize / 2, 0xffffff, 0.4)
            .setStrokeStyle(2, 0x00c3ff)
            .setInteractive({ cursor: 'pointer' })
            .setScrollFactor(0);

        const UpButton = this.add.sprite(btnX, height - 120, 'zoom-out')
            .setScale(2.5)
            .setScrollFactor(0);

        UpBg.on('pointerup', () => {
            this.button_pressed = true;
            this.input.stopPropagation();

            if (this.cellLevel > -5) {
                this.cellLevel--;
                const newZoom = 3 ** (this.cellLevel);
                const lodFactor = (3 ** -this.cellLevel);

                // Align active cell to new grid and stay there
                this.activeCell.x = Math.floor(this.activeCell.x / lodFactor) * lodFactor;
                this.activeCell.y = Math.floor(this.activeCell.y / lodFactor) * lodFactor;

                const targetX = this.activeCell.x * (256 / 3) + (128 / 3) * lodFactor;
                const targetY = this.activeCell.y * (256 / 3) + (128 / 3) * lodFactor;

                this.cameras.main.zoomTo(newZoom, 500, 'Cubic.easeOut', true);
                this.cameras.main.pan(targetX, targetY, 500, 'Cubic.easeOut');
                this.zoomSeeking = true;
                this.time.delayedCall(500, () => { this.zoomSeeking = false; });
            }
        });

        const DownBg = this.add.circle(btnX, height - 50, btnSize / 2, 0xffffff, 0.4)
            .setStrokeStyle(2, 0x01ff70)
            .setInteractive({ cursor: 'pointer' })
            .setScrollFactor(0);

        const DownButton = this.add.sprite(btnX, height - 50, 'zoom-in')
            .setScale(2.5)
            .setScrollFactor(0);

        DownBg.on('pointerup', () => {
            this.button_pressed = true;
            this.input.stopPropagation();

            if (this.cellLevel < 0) {
                this.cellLevel++;
                const newZoom = 3 ** (this.cellLevel);
                const lodFactor = (3 ** -this.cellLevel);

                // Shift focus to the CENTER sub-block of the current 3x3
                this.activeCell.x = Math.floor(this.activeCell.x / lodFactor) * lodFactor + lodFactor;
                this.activeCell.y = Math.floor(this.activeCell.y / lodFactor) * lodFactor + lodFactor;

                const targetX = this.activeCell.x * (256 / 3) + (128 / 3) * lodFactor;
                const targetY = this.activeCell.y * (256 / 3) + (128 / 3) * lodFactor;

                this.cameras.main.zoomTo(newZoom, 500, 'Cubic.easeOut', true);
                this.cameras.main.pan(targetX, targetY, 500, 'Cubic.easeOut');
                this.zoomSeeking = true;
                this.time.delayedCall(500, () => { this.zoomSeeking = false; });
            }
        });

        hudGroup.addMultiple([UpBg, UpButton, DownBg, DownButton, this.activeCellGfx, this.hudContainer, grid, background, cells, this.shader, this.backgroundShader, this.cellShader]);

        this.HUD_cam.ignore(this.debugGfx);
        this.cameras.main.ignore(hudGroup);

        const updateLayout = (width: number, height: number) => {
            this.HUD_cam.setSize(width, height);

            this.backgroundShader.setSize(width, height);
            this.cellShader.setSize(width, height);
            this.shader.setSize(width, height);

            const btnX = width - btnSize / 2 - 20;
            UpBg.setPosition(btnX, height - 120);
            UpButton.setPosition(btnX, height - 120);
            DownBg.setPosition(btnX, height - 50);
            DownButton.setPosition(btnX, height - 50);

            this.disconnectWarning.setPosition(width / 2, 40);
        };

        this.scale.on('resize', (gameSize: Phaser.Structs.Size) => {
            const { width, height } = gameSize;
            updateLayout(width, height);
        });

        updateLayout(width, height);

        // ! center the camera and active cell initially
        this.cameras.main.scrollX = (256 / 3) * (729 / 2) - this.scale.width / 2;
        this.cameras.main.scrollY = (256 / 3) * (729 / 2) - this.scale.height / 2;
        this.activeCell = new Phaser.Math.Vector2(Math.floor(729 / 2), Math.floor(729 / 2));

        // ! POINTER up EVENT
        this.input.on('pointerup', async (pointer: Phaser.Input.Pointer) => {
            if (this.button_pressed) {
                this.button_pressed = false;
                return;
            }

            if (this.isPlaying) return; // Can't move or play again while playing

            const cam = this.cameras.main;
            const pos = cam.getWorldPoint(pointer.x, pointer.y);

            const max_dim = 729 * (256 / 3);
            if (pos.x < 0 || pos.x >= max_dim || pos.y < 0 || pos.y >= max_dim) {
                return;
            }

            const previousCell = this.activeCell.clone();

            // Snapping logic to current LOD
            const lodFactor = (3 ** -this.cellLevel);
            const rawX = Math.floor(pos.x / (256 / 3));
            const rawY = Math.floor(pos.y / (256 / 3));

            this.activeCell.x = Math.floor(rawX / lodFactor) * lodFactor;
            this.activeCell.y = Math.floor(rawY / lodFactor) * lodFactor;

            // Double selecting a cell
            if (previousCell.x === this.activeCell.x && previousCell.y === this.activeCell.y) {
                // Check if the area is already taken
                const isTaken = this.isAreaTaken(this.activeCell.x, this.activeCell.y, lodFactor);

                if (isTaken) {
                    // Visual rejection if already filled
                    this.cameras.main.shake(100, 0.005);
                    this.rejectionTimer = 0.5; // Half-second red focus
                    return;
                }

                if (this.cellLevel < 0) {
                    // Zoom IN on double click
                    this.cellLevel++;
                    const newLod = (3 ** -this.cellLevel);

                    // Center on the middle sub-block
                    this.activeCell.x = Math.floor(this.activeCell.x / newLod) * newLod + newLod;
                    this.activeCell.y = Math.floor(this.activeCell.y / newLod) * newLod + newLod;

                    const newZoom = 3 ** this.cellLevel;
                    const targetX = this.activeCell.x * (256 / 3) + (128 / 3) * newLod;
                    const targetY = this.activeCell.y * (256 / 3) + (128 / 3) * newLod;

                    cam.zoomTo(newZoom, 500, 'Cubic.easeOut', true);
                    cam.pan(targetX, targetY, 500, 'Cubic.easeOut', true);
                } else {
                    // Level 0: Play
                    this.isPlaying = true;
                    try {
                        const result = await this.link.playCell(this.activeCell.x, this.activeCell.y);
                        const msg = result.Message;
                        if (!result.Success) {
                            this.cameras.main.shake(100, 0.005);
                            this.rejectionTimer = 0.5;
                        }
                        const popup = document.getElementById('popup')!;
                        if (popup) popup.textContent = `${msg} (Plays left: ${result.PlaysRemaining})`;
                    } catch (e) {
                        this.cameras.main.shake(100, 0.005);
                        this.rejectionTimer = 0.5;
                    } finally {
                        this.isPlaying = false;
                    }
                }
            } else {
                // Move to new cell without zooming (simple selection)
                this.zoomSeeking = true;
                this.time.delayedCall(400, () => { this.zoomSeeking = false; });
            }
        });

        setInterval(async () => {
            await this.CopyGridToTexture();
        }, 250);


        console.log(`create() done at: ${Date.now() - this.START_TIME}`);
    }

    override update(time: number, delta: number): void {
        const dt = delta / 1000;
        const cam = this.cameras.main;

        this.debugGfx.clear();
        this.activeCellGfx.clear();

        if (this.cursors.right.isDown && !this.isPlaying) {
            cam.scrollX += dt * 400 * (1 / cam.zoom);
        }

        if (this.cursors.left.isDown && !this.isPlaying) {
            cam.scrollX -= dt * 400 * (1 / cam.zoom);
        }

        if (this.cursors.down.isDown && !this.isPlaying) {
            cam.scrollY += dt * 400 * (1 / cam.zoom);
        }

        if (this.cursors.up.isDown && !this.isPlaying) {
            cam.scrollY -= dt * 400 * (1 / cam.zoom);
        }

        if (this.cursors.shift.isDown) {
            // cam.zoom = Math.min(cam.zoom * (1 + dt * 1.5), 3);
        }

        if (this.cursors.space.isUp) {
            // cam.zoom = Math.max(cam.zoom * (1 - dt * 1.5), 0.01);
            // if(this.currentUser == this.user_1) this.currentUser = this.user_2;
            // else this.currentUser = this.user_1;
        }


        if (this.zoomSeeking) {
            const lodFactor = (3 ** -this.cellLevel);
            const targetX = this.activeCell.x * (256 / 3) + (128 / 3) * lodFactor;
            const targetY = this.activeCell.y * (256 / 3) + (128 / 3) * lodFactor;

            const frustum = cam.worldView;
            const currentCenterX = frustum.x + frustum.width / 2;
            const currentCenterY = frustum.y + frustum.height / 2;

            const diffX = targetX - currentCenterX;
            const diffY = targetY - currentCenterY;

            const alpha = dt / (0.2 + dt);
            cam.scrollX += diffX * alpha;
            cam.scrollY += diffY * alpha;
        }

        this.shader.setUniform('cameraScrollX.value', cam.scrollX);
        this.shader.setUniform('cameraScrollY.value', cam.scrollY);
        this.shader.setUniform('zoom.value', cam.zoom);

        this.backgroundShader.setUniform('time.value', time);
        this.backgroundShader.setUniform('cameraScrollX.value', cam.scrollX);
        this.backgroundShader.setUniform('cameraScrollY.value', cam.scrollY);
        this.backgroundShader.setUniform('zoom.value', cam.zoom);

        this.cellShader.setUniform('time.value', time);
        this.cellShader.setUniform('cameraScrollX.value', cam.scrollX);
        this.cellShader.setUniform('cameraScrollY.value', cam.scrollY);
        this.cellShader.setUniform('zoom.value', cam.zoom);

        this.visibleArea = GridHandler.GetClippingFrustum(cam, this.grids)!;
        if (this.visibleArea) {
            // Subtle frustum debug
            this.debugGfx.lineStyle(2, 0x00c3ff, 0.3);
            this.debugGfx.strokeRect(
                this.visibleArea.x * (256 / 3),
                this.visibleArea.y * (256 / 3),
                -(this.visibleArea.width * (256 / 3)),
                -(this.visibleArea.height * (256 / 3))
            );
        }

        if (this.activeCell) {
            const cam = this.cameras.main;
            const cellSize = 256 / 3 * (3 ** -this.cellLevel);
            const worldX = this.activeCell.x * 256 / 3;
            const worldY = this.activeCell.y * 256 / 3;

            // Project world -> HUD screen coordinates
            let renderX = (worldX - cam.worldView.x) * cam.zoom;
            let renderY = (worldY - cam.worldView.y) * cam.zoom;
            const renderSize = cellSize * cam.zoom;

            if (this.rejectionTimer > 0) {
                this.rejectionTimer -= dt;
                // Add a rapid vibration offset
                renderX += Math.sin(time * 0.1) * 3;
                renderY += Math.cos(time * 0.1) * 3;
            }

            // Pulsing target reticle - Disable animation when playing
            const pulse = this.isPlaying ? 0 : (Math.sin(time / 200) + 1) / 2;
            const thickness = 2 + (pulse * 4);
            const alpha = this.isPlaying ? 0.8 : (0.5 + (pulse * 0.5));
            let reticleColor = this.rejectionTimer > 0 ? 0xff4444 : 0xffffff;

            if (this.isPlaying && this.rejectionTimer <= 0) {
                reticleColor = 0x888888; // Static Process Grey
            }

            this.activeCellGfx.lineStyle(thickness, reticleColor, alpha);
            this.activeCellGfx.strokeRect(renderX, renderY, renderSize, renderSize);

            // Corner brackets for the reticle
            const teamHexColor = this.link.Team === 'red' ? 0xff4444 : 0x00c3ff;
            const bracketSize = renderSize * 0.2;
            const bracketOutlineColor = this.rejectionTimer > 0 ? 0xffffff : teamHexColor;
            this.activeCellGfx.lineStyle(thickness + 2, bracketOutlineColor, 1);

            // Top-left
            this.activeCellGfx.beginPath();
            this.activeCellGfx.moveTo(renderX, renderY + bracketSize);
            this.activeCellGfx.lineTo(renderX, renderY);
            this.activeCellGfx.lineTo(renderX + bracketSize, renderY);
            this.activeCellGfx.strokePath();

            // Top-right
            this.activeCellGfx.beginPath();
            this.activeCellGfx.moveTo(renderX + renderSize - bracketSize, renderY);
            this.activeCellGfx.lineTo(renderX + renderSize, renderY);
            this.activeCellGfx.lineTo(renderX + renderSize, renderY + bracketSize);
            this.activeCellGfx.strokePath();

            // Bottom-left
            this.activeCellGfx.beginPath();
            this.activeCellGfx.moveTo(renderX, renderY + renderSize - bracketSize);
            this.activeCellGfx.lineTo(renderX, renderY + renderSize);
            this.activeCellGfx.lineTo(renderX + bracketSize, renderY + renderSize);
            this.activeCellGfx.strokePath();

            // Bottom-right
            this.activeCellGfx.beginPath();
            this.activeCellGfx.moveTo(renderX + renderSize - bracketSize, renderY + renderSize);
            this.activeCellGfx.lineTo(renderX + renderSize, renderY + renderSize);
            this.activeCellGfx.lineTo(renderX + renderSize, renderY + renderSize - bracketSize);
            this.activeCellGfx.strokePath();
        }

        const teamColor = this.link.Team === 'red' ? '#ff4444' : '#00c3ff';
        this.text.setText([
            `OPERATOR: ${this.link.Name.toUpperCase()}`,
            `TEAM: ${this.link.Team.toUpperCase()}`,
            `--- SYSTEM STATS ---`,
            `LOD LEVEL: ${-this.cellLevel}`,
            `COORDINATES: ${Math.floor(this.activeCell.x)}, ${Math.floor(this.activeCell.y)}`,
            `ZOOM SCALE: ${UTILS.fmtString(cam.zoom)}x`,
            `FPS: ${Math.round(1000 / delta)}`,
            `---`,
            `TAP HUD TO MINIMIZE`
        ]).setColor(teamColor);

    }

}
