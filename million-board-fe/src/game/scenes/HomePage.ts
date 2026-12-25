import { Scene } from "phaser";
import { Link } from "../../link/link";
import { CONFIG } from "../../config";



export class HomePage extends Scene {

    constructor() {
        super("HomePage");
    }

    preload() {
        this.load.image("background", "/assets/bg.png");
    }

    create() {
        const { width, height } = this.scale;
        const bg = this.add.tileSprite(0, height, width, height, "background");
        bg.setOrigin(0, 1);
        bg.setInteractive();

        // Initialize snapshot texture
        const snapshotTexture = this.textures.createCanvas('snapshotTexture', 729, 729)!;
        const snapTex = this.textures.get('snapshotTexture');
        snapTex.setFilter(Phaser.Textures.NEAREST);

        const tmpImage = snapshotTexture.context.createImageData(729, 729);
        const gridData = new Uint32Array(tmpImage.data.buffer);

        const snapshotSprite = this.add.sprite(width / 2, height / 2, 'snapshotTexture');
        // Scale to fit the entire viewport
        const scaleX = width / 729;
        const scaleY = height / 729;
        const maxScale = Math.max(scaleX, scaleY);
        snapshotSprite.setScale(maxScale);
        snapshotSprite.setAlpha(0); // start invisible, fade in after load

        let isServerOnline = false;
        let lastSuccessfulLoad = false;

        const serverStatusText = this.add.text(width - 20, 20, "جاري الاتصال...", {
            fontSize: '14px',
            color: '#94a3b8',
            fontStyle: 'bold',
            fontFamily: 'Arial'
        }).setOrigin(1, 0);

        // UI State
        let isConnecting = false;

        const uiContainer = this.add.container(width / 2, height / 2 + 100);

        // Background Panel
        const panel = this.add.rectangle(0, 0, 340, 320, 0x0f172a, 0.85);
        panel.setStrokeStyle(2, 0x1e293b);
        uiContainer.add(panel);

        // Replace the title line with this:
        const titleBase = this.add.text(0, -120, "الرقعة", {
            fontSize: '40px',
            color: '#00c3ff',
            fontStyle: 'bold',
            fontFamily: 'Arial'
        }).setOrigin(0.5);
        titleBase.setShadow(0, 0, '#00c3ff', 15, true, true);

        // Add the exponent "3⁶" as a technical detail - moved to the LEFT for Arabic RTL
        const exponent = this.add.text(titleBase.x - (titleBase.width / 2) - 5, -135, "6", {
            fontSize: '20px',
            color: '#94a3b8',
            fontStyle: 'bold',
            fontFamily: 'monospace'
        }).setOrigin(1, 0.5);

        // Floating animation for the exponent
        this.tweens.add({
            targets: exponent,
            y: exponent.y - 5,
            duration: 1500,
            yoyo: true,
            repeat: -1,
            ease: 'Sine.easeInOut'
        });

        uiContainer.add([titleBase, exponent]);

        // Game Description Text (Arabic) - Separate from the sign-in container
        const gameDescription = this.add.text(width / 2, height / 2 - 240,
            "رقعة المليون: تحدي استراتيجي في شبكة عملاقة.\n" +
            "سيطر على المربعات الصغيرة لتفوز بالكبيرة وتغزو الشبكة.", {
            fontSize: '18px',
            color: '#e2e8f0',
            align: 'center',
            fontFamily: 'Arial',
            lineSpacing: 8,
            fontStyle: 'bold'
        }).setOrigin(0.5);
        gameDescription.setShadow(0, 0, '#00c3ff', 10, true, true);

        // Add smooth floating animation to description
        this.tweens.add({
            targets: gameDescription,
            y: gameDescription.y - 15,
            duration: 2500,
            yoyo: true,
            repeat: -1,
            ease: 'Sine.easeInOut'
        });

        const inputFields: { element: Phaser.GameObjects.DOMElement, label: Phaser.GameObjects.Text, yOffset: number }[] = [];

        // Helper to create input fields
        const createField = (y: number, labelText: string, placeholder: string, isPassword: boolean) => {
            const worldY = height / 2 + 100 + y;

            const label = this.add.text(width / 2 - 150, worldY - 45, labelText, {
                fontSize: '14px',
                color: '#94a3b8',
                fontStyle: 'bold',
                fontFamily: 'Arial'
            });

            // Create a real HTML input element at absolute world coordinates
            const element = this.add.dom(width / 2, worldY, 'input').setClassName('login-input');
            element.setOrigin(0.5);
            const input = element.node as HTMLInputElement;
            input.placeholder = placeholder;
            if (isPassword) input.type = 'password';

            inputFields.push({ element, label, yOffset: y });

            return input;
        };

        const nameInputNode = createField(-40, "اسم اللاعب", "الاسم", false);
        const passwordInputNode = createField(50, "كلمة السر", "كلمة السر", true);

        // Buttons
        const startBtnBox = this.add.rectangle(0, 130, 300, 55, 0x00c3ff);
        startBtnBox.setInteractive({ cursor: 'pointer' });
        const startBtnText = this.add.text(0, 130, "ادخل اللعبة", {
            fontSize: '20px',
            color: '#ffffff',
            fontStyle: 'bold'
        }).setOrigin(0.5);
        uiContainer.add([startBtnBox, startBtnText]);


        const updateLayout = (w: number, h: number) => {
            bg.setSize(w, h);
            bg.setPosition(0, h);

            snapshotSprite.setPosition(w / 2, h / 2);
            const sX = w / 729;
            const sY = h / 729;
            snapshotSprite.setScale(Math.max(sX, sY));

            serverStatusText.setPosition(w - 20, 20);

            // Anchor UI Panel to the bottom (200px from center of panel to bottom edge)
            const uiY = h - 220;
            uiContainer.setPosition(w / 2, uiY);

            // Reposition Input Fields relative to the new UI Panel anchor
            inputFields.forEach(field => {
                const worldY = uiY + field.yOffset;
                field.element.setPosition(w / 2, worldY);
                field.label.setPosition(w / 2 - 150, worldY - 45);
            });

            // Anchor Description to the top
            gameDescription.setPosition(w / 2, 110);
        };

        this.scale.on('resize', (gameSize: Phaser.Structs.Size) => {
            const { width: w, height: h } = gameSize;
            updateLayout(w, h);
        });

        updateLayout(width, height);



        // Helper to update UI state based on connection
        const updateInputEnabledState = () => {
            const alpha = isServerOnline ? 1 : 0.5;
            const pointer = (isServerOnline && !isConnecting) ? 'pointer' : 'default';

            uiContainer.setAlpha(alpha);
            startBtnBox.setInteractive({ cursor: pointer });
            nameInputNode.disabled = !isServerOnline;
            passwordInputNode.disabled = !isServerOnline;
        };

        const checkConnection = async () => {
            try {
                const alive = await Link.ping(CONFIG.BACKEND_URL);

                if (alive) {
                    if (!isServerOnline) {
                        isServerOnline = true;
                        serverStatusText.setText("متصل").setColor('#00ff00');
                        updateInputEnabledState();
                    }

                    // Only fetch the heavy snapshot if we haven't loaded it successfully yet
                    if (!lastSuccessfulLoad) {
                        const packedData = await Link.getSnapshotGrid(CONFIG.BACKEND_URL);
                        if (packedData && packedData.cells) {
                            const unpacked = this.unpackResponse(packedData);
                            for (let i = 0; i < 729 * 729; i++) {
                                const cell = unpacked[i];
                                if (cell === 1) {
                                    gridData[i] = 0XE00000FF; // Blue
                                } else if (cell === 2) {
                                    gridData[i] = 0XE0FF0000; // Red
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
                            lastSuccessfulLoad = true;
                        }
                    } else {
                        snapshotSprite.setAlpha(1);
                    }
                } else {
                    throw new Error("Server down");
                }
            } catch (e) {
                isServerOnline = false;
                serverStatusText.setText("فشل الاتصال بالخادم").setColor('#ff4444');
                updateInputEnabledState();
                snapshotSprite.setAlpha(0.2); // Dim the background if server is dead
            }

            // Schedule next check with jitter (500ms + 0-1000ms)
            this.time.delayedCall(500 + Math.random() * 1000, checkConnection);
        };

        // Start connection loop
        checkConnection();

        const errorText = this.add.text(0, 195, "", {
            fontSize: '22px',
            color: '#ff4444',
            fontStyle: 'bold',
            fontFamily: 'Arial',
            stroke: '#000000',
            strokeThickness: 2
        }).setOrigin(0.5);
        uiContainer.add(errorText);

        const showError = (message: string) => {
            errorText.setText(message);
            this.tweens.add({
                targets: errorText,
                scale: 1.2,
                duration: 500,
                yoyo: true,
                ease: 'Back.easeOut'
            });
        };

        // Submit Logic
        startBtnBox.on('pointerup', async () => {
            if (isConnecting || !isServerOnline) return;

            const nameValue = nameInputNode.value.trim();
            const passwordValue = passwordInputNode.value.trim();

            if (!nameValue || !passwordValue) {
                showError("يرجى إدخال الاسم وكلمة السر");
                return;
            }

            isConnecting = true;
            errorText.setText("");
            startBtnBox.setFillStyle(0x334155);
            startBtnText.setText("جاري الدخول...");

            const link_1 = new Link(nameValue, passwordValue, CONFIG.BACKEND_URL);

            try {
                await link_1.initialize();

                this.scene.start("TutorialPage", { link_1 });
            } catch (err: any) {
                isConnecting = false;
                startBtnBox.setFillStyle(0x00c3ff);
                startBtnText.setText("ادخل اللعبة");

                if (err.message === "AUTH_FAILED") {
                    showError("اسم المستخدم أو كلمة السر غير صحيحة");
                } else if (err.message === "TOO_MANY_ATTEMPTS") {
                    showError("محاولات كثيرة، يرجى الانتظار قليلاً");
                } else {
                    showError("عذراً، فشل الاتصال بالخادم");
                }
            }
        });

        // Hover effect for button
        startBtnBox.on('pointerover', () => { if (!isConnecting) startBtnBox.setFillStyle(0x33d1ff); });
        startBtnBox.on('pointerout', () => { if (!isConnecting) startBtnBox.setFillStyle(0x00c3ff); });
    }

    update() {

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