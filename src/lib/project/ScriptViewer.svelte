<script lang="ts">
    import { onMount, onDestroy } from "svelte";

    export let projectId: string;
    export let selectedSceneIndex: number | null = null;

    let html = "";
    let format = "";
    let loading = true;
    let error = "";
    let containerEl: HTMLDivElement;
    let canvasContainerEl: HTMLDivElement;
    let scrollEl: HTMLDivElement;
    let pdfLoading = false;
    let pdfError = "";
    let scale = 1.0;
    let pdfDoc: any = null;

    const MIN_SCALE = 0.5;
    const MAX_SCALE = 3.0;
    const SCALE_STEP = 0.25;

    onMount(async () => {
        await loadScript();
    });

    onDestroy(() => {
        if (scrollEl) scrollEl.removeEventListener("wheel", handleWheel);
    });

    async function loadScript() {
        try {
            const res = await fetch(
                `http://localhost:8765/api/projects/${projectId}/script/html`,
            );
            if (!res.ok) throw new Error();
            format = res.headers.get("X-Script-Format") ?? "fdx";

            if (format === "pdf") {
                const blob = await res.blob();
                loading = false;
                await renderPDF(blob);
            } else {
                html = await res.text();
                loading = false;
            }
        } catch {
            error = "No hay guión importado";
            loading = false;
        }
    }

    async function waitForPDFJS(retries = 20): Promise<any> {
        for (let i = 0; i < retries; i++) {
            if ((window as any).pdfjsLib) return (window as any).pdfjsLib;
            await new Promise(r => setTimeout(r, 100));
        }
        throw new Error("PDF.js no cargó");
    }

    async function renderPDF(blob: Blob) {
        pdfLoading = true;
        try {
            const pdfjsLib = await waitForPDFJS();
            const arrayBuffer = await blob.arrayBuffer();
            pdfDoc = await pdfjsLib.getDocument({ data: arrayBuffer }).promise;
            await renderAllPages();

            // Registramos el listener de wheel después de que el scroll esté en el DOM
            await new Promise(r => setTimeout(r, 100));
            if (scrollEl) scrollEl.addEventListener("wheel", handleWheel, { passive: false });
        } catch (e) {
            pdfError = "Error al renderizar el PDF";
            console.error(e);
        } finally {
            pdfLoading = false;
        }
    }

    async function renderAllPages() {
        if (!pdfDoc || !canvasContainerEl) return;
        canvasContainerEl.innerHTML = "";
        for (let pageNum = 1; pageNum <= pdfDoc.numPages; pageNum++) {
            const page = await pdfDoc.getPage(pageNum);
            const viewport = page.getViewport({ scale });

            const canvas = document.createElement("canvas");
            canvas.width = viewport.width;
            canvas.height = viewport.height;
            canvas.className = "pdf-page";
            canvasContainerEl.appendChild(canvas);

            const ctx = canvas.getContext("2d");
            await page.render({ canvasContext: ctx, viewport }).promise;
        }
    }

    function handleWheel(e: WheelEvent) {
        if (!e.metaKey && !e.ctrlKey) return;
        if (e.deltaY === 0) return;
        e.preventDefault();
        const delta = e.deltaY > 0 ? -SCALE_STEP : SCALE_STEP;
        setScale(scale + delta);
    }

    async function setScale(newScale: number) {
        scale = Math.min(MAX_SCALE, Math.max(MIN_SCALE, newScale));
        if (pdfDoc) await renderAllPages();
    }

    $: if (selectedSceneIndex !== null && containerEl && html) {
        highlightAndScroll(selectedSceneIndex);
    }

    function highlightAndScroll(index: number) {
        if (!containerEl) return;
        containerEl
            .querySelectorAll(".scene-heading.highlighted")
            .forEach((el) => el.classList.remove("highlighted"));
        const target = containerEl.querySelector(`#scene-${index}`) as HTMLElement;
        if (!target) return;
        target.classList.add("highlighted");
        target.scrollIntoView({ behavior: "smooth", block: "center" });
    }
</script>

<div class="script-viewer">
    {#if loading}
        <div class="state-center">
            <span class="muted">Cargando guión...</span>
        </div>
    {:else if error}
        <div class="state-center">
            <p class="empty-title">Sin guión importado</p>
            <p class="muted">Importá un guión desde el header del proyecto</p>
        </div>
    {:else if format === "pdf"}
        <div class="script-scroll" bind:this={scrollEl}>
            {#if pdfLoading}
                <div class="state-center">
                    <span class="muted">Renderizando PDF...</span>
                </div>
            {:else if pdfError}
                <div class="state-center">
                    <p class="empty-title">Error al cargar el PDF</p>
                    <p class="muted">{pdfError}</p>
                </div>
            {/if}
            <div class="pdf-canvas-container" bind:this={canvasContainerEl}></div>
        </div>
        <div class="zoom-controls">
            <button class="zoom-btn" on:click={() => setScale(scale - SCALE_STEP)} disabled={scale <= MIN_SCALE}>−</button>
            <span class="zoom-label">{Math.round(scale * 100)}%</span>
            <button class="zoom-btn" on:click={() => setScale(scale + SCALE_STEP)} disabled={scale >= MAX_SCALE}>+</button>
        </div>
    {:else}
        <div class="script-scroll">
            <div class="script-page">
                <div class="script-content" bind:this={containerEl}>
                    {@html html}
                </div>
            </div>
        </div>
    {/if}
</div>

<style>
    .script-viewer {
        height: 100%;
        display: flex;
        flex-direction: column;
        overflow: hidden;
        background: var(--bg-secondary);
        position: relative;
    }

    .script-scroll {
        flex: 1;
        overflow: auto;
        padding: 32px 16px;
    }

    .script-page {
        width: 680px;
        min-width: 680px;
        margin: 0 auto;
        background: var(--bg-primary);
        border: 0.5px solid var(--border-subtle);
        border-radius: 4px;
        padding: 48px 96px 48px 144px;
        position: relative;
    }

    .script-content {
        font-family: "Courier New", Courier, monospace;
        font-size: 12px;
        line-height: 1.6;
        color: var(--text-primary);
        width: 100%;
    }

    .pdf-canvas-container {
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 12px;
        padding-bottom: 80px;
        min-width: min-content;
    }

    :global(.pdf-page) {
        display: block;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
        border-radius: 2px;
    }

    /* Zoom controls */
    .zoom-controls {
        position: absolute;
        bottom: 20px;
        right: 20px;
        display: flex;
        align-items: center;
        gap: 6px;
        background: var(--bg-primary);
        border: 0.5px solid var(--border-subtle);
        border-radius: 8px;
        padding: 6px 10px;
        box-shadow: 0 2px 8px rgba(0,0,0,0.12);
    }

    .zoom-btn {
        width: 24px;
        height: 24px;
        border: none;
        background: transparent;
        color: var(--text-primary);
        font-size: 16px;
        cursor: pointer;
        border-radius: 4px;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 0;
        line-height: 1;
    }

    .zoom-btn:hover:not(:disabled) {
        background: var(--bg-secondary);
    }

    .zoom-btn:disabled {
        opacity: 0.3;
        cursor: default;
    }

    .zoom-label {
        font-size: 11px;
        color: var(--text-secondary);
        min-width: 36px;
        text-align: center;
        font-variant-numeric: tabular-nums;
    }

    :global(.script-content p) {
        margin: 0;
        padding: 0;
        white-space: pre-wrap;
        word-break: break-word;
    }

    :global(.script-content .scene-heading) {
        font-weight: 700;
        text-transform: uppercase;
        margin: 24px 0 8px;
        padding: 0;
        border-radius: 3px;
        transition: background 0.2s;
        scroll-margin-top: 40px;
        position: relative;
        display: block;
    }

    :global(.script-content .scene-num) {
        position: absolute;
        left: -52px;
        top: 0;
        font-size: 12px;
        font-weight: 700;
        color: var(--text-tertiary);
        font-family: "Courier New", Courier, monospace;
        min-width: 40px;
        text-align: right;
    }

    :global(.script-content .scene-heading.highlighted) {
        background: rgba(255, 220, 50, 0.2);
        outline: 1.5px solid rgba(255, 200, 0, 0.4);
    }

    @media (prefers-color-scheme: dark) {
        :global(.script-content .scene-heading.highlighted) {
            background: rgba(255, 200, 0, 0.1);
            outline-color: rgba(255, 200, 0, 0.25);
        }
    }

    :global(.script-content .action) { margin: 6px 0; }

    :global(.script-content .character) {
        margin: 14px 0 0;
        padding-left: 35%;
        font-weight: 600;
        text-transform: uppercase;
    }

    :global(.script-content .dialogue) {
        margin: 2px 0;
        padding-left: 20%;
        padding-right: 15%;
    }

    :global(.script-content .parenthetical) {
        margin: 2px 0;
        padding-left: 28%;
        padding-right: 20%;
        font-style: italic;
        color: var(--text-secondary);
    }

    :global(.script-content .transition) {
        margin: 16px 0;
        text-align: right;
        text-transform: uppercase;
        color: var(--text-secondary);
    }

    .state-center {
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        height: 100%;
        gap: 6px;
        text-align: center;
    }

    .empty-title {
        font-size: 13px;
        font-weight: 500;
        color: var(--text-primary);
    }

    .muted {
        font-size: 12px;
        color: var(--text-tertiary);
    }
</style>
