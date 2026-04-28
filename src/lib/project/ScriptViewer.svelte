<script lang="ts">
    import { onMount } from "svelte";

    export let projectId: string;
    export let selectedSceneIndex: number | null = null;

    let html = "";
    let format = "";
    let loading = true;
    let error = "";
    let containerEl: HTMLDivElement;

    onMount(async () => {
        await loadScript();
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
                html = URL.createObjectURL(blob);
            } else {
                html = await res.text();
            }
        } catch {
            error = "No hay guión importado";
        } finally {
            loading = false;
        }
    }

    $: if (selectedSceneIndex !== null && containerEl && html) {
        highlightAndScroll(selectedSceneIndex);
    }

    function highlightAndScroll(index: number) {
        if (!containerEl) return;
        containerEl
            .querySelectorAll(".scene-heading.highlighted")
            .forEach((el) => {
                el.classList.remove("highlighted");
            });
        const target = containerEl.querySelector(
            `#scene-${index}`,
        ) as HTMLElement;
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
        <iframe src={html} title="Guión" class="pdf-viewer"></iframe>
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
    }

    .script-scroll {
        flex: 1;
        overflow-y: auto;
        padding: 32px 16px;
    }

    /* Página de guión con ancho fijo */
    .script-page {
        width: 680px;
        min-width: 680px;
        margin: 0 auto;
        background: var(--bg-primary);
        border: 0.5px solid var(--border-subtle);
        border-radius: 4px;
        padding: 48px 96px 48px 144px; /* top right bottom left — margen izq más ancho */
        position: relative;
    }

    .script-content {
        font-family: "Courier New", Courier, monospace;
        font-size: 12px;
        line-height: 1.6;
        color: var(--text-primary);
        width: 100%;
    }

    /* Reset de párrafos */
    :global(.script-content p) {
        margin: 0;
        padding: 0;
        white-space: pre-wrap;
        word-break: break-word;
    }

    /* Encabezado de escena */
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

    /* Número de escena — flota en el margen izquierdo */
    :global(.script-content .scene-num) {
        position: absolute;
        left: -52px;
        top: 0;
        font-size: 12px;
        font-weight: 700;
        text-transform: uppercase;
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

    /* Acotación */
    :global(.script-content .action) {
        margin: 6px 0;
    }

    /* Personaje — centrado en la página */
    :global(.script-content .character) {
        margin: 14px 0 0;
        padding-left: 35%;
        font-weight: 600;
        text-transform: uppercase;
    }

    /* Diálogo */
    :global(.script-content .dialogue) {
        margin: 2px 0;
        padding-left: 20%;
        padding-right: 15%;
    }

    /* Paréntesis */
    :global(.script-content .parenthetical) {
        margin: 2px 0;
        padding-left: 28%;
        padding-right: 20%;
        font-style: italic;
        color: var(--text-secondary);
    }

    /* Transición */
    :global(.script-content .transition) {
        margin: 16px 0;
        text-align: right;
        text-transform: uppercase;
        color: var(--text-secondary);
    }

    .pdf-viewer {
        flex: 1;
        width: 100%;
        border: none;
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
