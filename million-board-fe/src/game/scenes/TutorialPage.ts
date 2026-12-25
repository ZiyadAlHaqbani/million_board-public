import { Scene } from "phaser";
import { Link } from "../../link/link";
import { CONFIG } from "../../config";

export class TutorialPage extends Scene {
    private link_1: Link;

    constructor() {
        super("TutorialPage");
    }

    init(data: { link_1: Link }) {
        this.link_1 = data.link_1;
    }

    create() {
        const { width, height } = this.scale;

        // 1. Static Dark Background (fallback)
        this.add.rectangle(0, 0, width, height, 0x000000).setOrigin(0, 0);

        // 2. Snapshot Background approach from HomePage
        const snapshotTexture = this.textures.createCanvas('tutorialSnapshotTexture', 729, 729)!;
        const snapTex = this.textures.get('tutorialSnapshotTexture');
        snapTex.setFilter(Phaser.Textures.NEAREST);

        const tmpImage = snapshotTexture.context.createImageData(729, 729);
        const gridData = new Uint32Array(tmpImage.data.buffer);

        const snapshotSprite = this.add.sprite(width / 2, height / 2, 'tutorialSnapshotTexture');
        const scaleX = width / 729;
        const scaleY = height / 729;
        const maxScale = Math.max(scaleX, scaleY);
        snapshotSprite.setScale(maxScale);
        snapshotSprite.setAlpha(0);

        // Fetch snapshot
        Link.getSnapshotGrid(CONFIG.BACKEND_URL).then(packedData => {
            if (packedData && packedData.cells) {
                const unpacked = this.unpackResponse(packedData);
                for (let i = 0; i < 729 * 729; i++) {
                    const cell = unpacked[i];
                    if (cell === 1) {
                        gridData[i] = 0XE00000FF; // Blue
                    } else if (cell === 2) {
                        gridData[i] = 0XE0FF0000; // Red
                    } else if (cell === 3) {
                        gridData[i] = 0XE0888888; // Gray for Tie
                    } else {
                        gridData[i] = 0x00000000; // Transparent
                    }
                }

                snapshotTexture.context.putImageData(tmpImage, 0, 0);
                const ctx = snapshotTexture.context;

                // LOD 1 (3x3 pixels) - White
                ctx.beginPath();
                ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)';
                ctx.lineWidth = 1;
                for (let i = 0; i <= 729; i += 3) {
                    ctx.moveTo(i, 0); ctx.lineTo(i, 729);
                    ctx.moveTo(0, i); ctx.lineTo(729, i);
                }
                ctx.stroke();

                // LOD 3 (27x27 pixels) - Black
                ctx.beginPath();
                ctx.strokeStyle = 'rgba(0, 0, 0, 0.5)';
                ctx.lineWidth = 2;
                for (let i = 0; i <= 729; i += 27) {
                    ctx.moveTo(i, 0); ctx.lineTo(i, 729);
                    ctx.moveTo(0, i); ctx.lineTo(729, i);
                }
                ctx.stroke();

                // LOD 5 (243x243 pixels) - White
                ctx.beginPath();
                ctx.strokeStyle = 'rgba(255, 255, 255, 0.5)';
                ctx.lineWidth = 4;
                for (let i = 0; i <= 729; i += 243) {
                    ctx.moveTo(i, 0); ctx.lineTo(i, 729);
                    ctx.moveTo(0, i); ctx.lineTo(729, i);
                }
                ctx.stroke();

                snapshotTexture.refresh();
                this.tweens.add({
                    targets: snapshotSprite,
                    alpha: 1,
                    duration: 500
                });
            }
        });

        // 3. Rules Panel
        const rulesContainer = this.add.container(width / 2, height / 2);

        const panelWidth = 600;
        const panelHeight = 500;
        const panel = this.add.rectangle(0, 0, panelWidth, panelHeight, 0x0f172a, 0.9);
        panel.setStrokeStyle(2, 0x00c3ff);
        rulesContainer.add(panel);

        const title = this.add.text(0, -panelHeight / 2 + 50, "طريقة اللعب", {
            fontSize: '36px',
            color: '#00c3ff',
            fontStyle: 'bold',
            fontFamily: 'Arial',
            rtl: true
        }).setOrigin(0.5);
        title.setShadow(0, 0, '#00c3ff', 10, true, true);
        rulesContainer.add(title);

        const rules = [
            "• سيتم إلحاقك عشوائياً بأحد الجناحين: الفريق الأحمر أو الفريق الأزرق.",
            "المس الخانة للتحديد, المس الخانة مرة اخرى لاختيارها",
            "• تتبع الموادهة قواعد 'إكس-أو' التقليدية، لكن على نطاق هائل.",
            "• الفوز في رقعة صغرى يمنح فريقك سيطرة على خلية في المستوى الذي يعلوها.",
            "• تتكون اللعبة من 6 مستويات متداخلة من التحدي والعمق الإستراتيجي.",
            "• الفريق الأول الذي يفرض سيطرته على المستوى السادس والأخير هو الفائز."
        ];

        rules.forEach((rule, index) => {
            const ruleText = this.add.text(panelWidth / 2 - 40, -panelHeight / 2 + 130 + (index * 65), rule, {
                fontSize: '20px',
                color: '#e2e8f0',
                fontFamily: 'Arial',
                align: 'right',
                wordWrap: { width: panelWidth - 80 },
                rtl: true
            }).setOrigin(1, 0);
            rulesContainer.add(ruleText);
        });

        const footer = this.add.text(0, panelHeight / 2 - 40, "انقر في أي مكان لبدء المهمة", {
            fontSize: '18px',
            color: '#94a3b8',
            fontFamily: 'Arial',
            rtl: true
        }).setOrigin(0.5);

        this.tweens.add({
            targets: footer,
            alpha: 0.4,
            duration: 800,
            yoyo: true,
            repeat: -1
        });
        rulesContainer.add(footer);

        const updateLayout = (w: number, h: number) => {
            snapshotSprite.setPosition(w / 2, h / 2);
            const sX = w / 729;
            const sY = h / 729;
            snapshotSprite.setScale(Math.max(sX, sY));

            rulesContainer.setPosition(w / 2, h / 2);
        };

        this.scale.on('resize', (gameSize: Phaser.Structs.Size) => {
            const { width: w, height: h } = gameSize;
            updateLayout(w, h);
        });

        updateLayout(width, height);

        // Transition logic
        this.input.on('pointerup', () => {
            this.scene.start("FirstPage", { link_1: this.link_1 });
        });
    }

    private unpackResponse(response: { cells: Uint8Array, frustum: { x: number, y: number, width: number, height: number } }): Uint8Array {
        const totalCells = response.frustum.width * response.frustum.height;
        const unpackedCells = new Uint8Array(totalCells);
        const packedData = response.cells;

        let cellIndex = 0;
        const fullBytes = Math.floor(totalCells / 4);

        for (let i = 0; i < fullBytes; i++) {
            const byte = packedData[i];
            unpackedCells[cellIndex++] = (byte >> 0) & 3;
            unpackedCells[cellIndex++] = (byte >> 2) & 3;
            unpackedCells[cellIndex++] = (byte >> 4) & 3;
            unpackedCells[cellIndex++] = (byte >> 6) & 3;
        }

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
}
