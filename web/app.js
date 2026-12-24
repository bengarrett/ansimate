(() => {
  const go = new Go();
  let wasmReady = false;
  let currentFileBytes = null;
  let currentFileName = "ansimation";
  let activeBlobUrl = null;
  let activeFrameBlobUrl = null;

  const ansimateForm = document.getElementById("ansimateForm");
  const wasmStatus = document.getElementById("wasmStatus");
  const filePicker = document.getElementById("filePicker");
  const dropzone = document.getElementById("dropzone");
  const selectedFileInfo = document.getElementById("selectedFileInfo");
  const statusMessage = document.getElementById("statusMessage");

  const previewContainer = document.getElementById("previewContainer");
  const previewLoading = document.getElementById("previewLoading");
  const previewPlaceholder = previewContainer.querySelector(".preview-placeholder");
  const previewImage = document.getElementById("previewImage");
  const resultMeta = document.getElementById("resultMeta");
  const metaInputSize = document.getElementById("metaInputSize");
  const metaWebpSize = document.getElementById("metaWebpSize");
  const metaPlaytime = document.getElementById("metaPlaytime");
  const metaTime = document.getElementById("metaTime");
  const downloadBtn = document.getElementById("downloadBtn");
  const downloadFrameBtn = document.getElementById("downloadFrameBtn");
  const sampleLink = document.getElementById("sampleLink");

  // Format bytes into human readable string
  function formatBytes(bytes) {
    if (bytes < 1024) return bytes + " B";
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + " KB";
    return (bytes / (1024 * 1024)).toFixed(2) + " MB";
  }

  // Parse total animation playtime (in seconds) and frame count from WebP container
  function getWebpPlaytime(bytes) {
    if (!bytes || bytes.length < 16) return null;

    const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
    if (
      bytes[0] !== 0x52 ||
      bytes[1] !== 0x49 ||
      bytes[2] !== 0x46 ||
      bytes[3] !== 0x46 ||
      bytes[8] !== 0x57 ||
      bytes[9] !== 0x45 ||
      bytes[10] !== 0x42 ||
      bytes[11] !== 0x50
    ) {
      return null;
    }

    let offset = 12;
    let totalMs = 0;
    let frames = 0;

    while (offset + 8 <= bytes.length) {
      const fourcc = String.fromCharCode(
        bytes[offset],
        bytes[offset + 1],
        bytes[offset + 2],
        bytes[offset + 3]
      );
      const chunkSize = view.getUint32(offset + 4, true);
      offset += 8;

      if (fourcc === "ANMF" && offset + 15 <= bytes.length) {
        frames++;
        const durMs =
          bytes[offset + 12] |
          (bytes[offset + 13] << 8) |
          (bytes[offset + 14] << 16);
        totalMs += durMs;
      }

      offset += chunkSize + (chunkSize % 2);
    }

    if (frames === 0) return null;
    return {
      durationSec: (totalMs / 1000).toFixed(2),
      frames,
    };
  }

  // Initialize WebAssembly
  async function initWasm() {
    try {
      const response = await fetch("ansimate-web.wasm");
      if (!response.ok) {
        throw new Error(`Failed to fetch ansimate-web.wasm (${response.status} ${response.statusText})`);
      }
      const { instance } = await WebAssembly.instantiateStreaming(response, go.importObject);
      go.run(instance);
      wasmReady = true;
      wasmStatus.textContent = "Ready v" + globalThis.ansimate.version();
      if (currentFileBytes) {
        triggerConvert();
      } else {
        loadSample(false);
      }
    } catch (err) {
      console.error("WASM load error:", err);
      wasmStatus.textContent = "WASM Failed";
      showStatus("Could not load WebAssembly module: " + err.message, "error");
    }
  }

  function showStatus(msg, type = "error") {
    statusMessage.textContent = msg;
    statusMessage.className = `status-message ${type}`;
    statusMessage.classList.remove("hidden");
  }

  function clearStatus() {
    statusMessage.classList.add("hidden");
    statusMessage.textContent = "";
  }

  function syncModeControls() {
    const mode = document.querySelector('input[name="mode"]:checked')?.value || "vga";
    const isStatic = mode === "topaz";
    document.getElementById("baudRate").disabled = isStatic;
    document.getElementById("fps").disabled = isStatic;
    document.getElementById("delay").disabled = isStatic;
  }

  // Handle file selection
  function handleFile(file) {
    clearStatus();
    currentFileName = file.name.replace(/\.[^/.]+$/, "");
    const reader = new FileReader();
    reader.onload = (e) => {
      currentFileBytes = new Uint8Array(e.target.result);
      if (currentFileBytes.includes(0x9b)) {
        const topazRadio = document.querySelector('input[name="mode"][value="topaz"]');
        if (topazRadio) topazRadio.checked = true;
        document.getElementById("palette").value = "amiga";
      }
      syncModeControls();
      selectedFileInfo.textContent = `Selected: ${file.name} (${formatBytes(currentFileBytes.length)})`;
      selectedFileInfo.classList.remove("hidden");
      if (wasmReady) {
        triggerConvert();
      }
    };
    reader.onerror = () => showStatus("Failed to read file", "error");
    reader.readAsArrayBuffer(file);
  }

  // Drag and drop events
  dropzone.addEventListener("dragover", (e) => {
    e.preventDefault();
    dropzone.classList.add("dragover");
  });
  dropzone.addEventListener("dragleave", () => dropzone.classList.remove("dragover"));
  dropzone.addEventListener("drop", (e) => {
    e.preventDefault();
    dropzone.classList.remove("dragover");
    if (e.dataTransfer.files && e.dataTransfer.files.length > 0) {
      handleFile(e.dataTransfer.files[0]);
    }
  });
  filePicker.addEventListener("change", (e) => {
    if (e.target.files && e.target.files.length > 0) {
      handleFile(e.target.files[0]);
    }
  });

  let loadingSample = false;

  async function loadSample(scrollToTop = true) {
    if (loadingSample) return;
    loadingSample = true;

    try {
      const fetchUrl = sampleLink?.dataset.fetchUrl || sampleLink?.href || "defacto2.ans";
      const response = await fetch(fetchUrl);
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }

      const blob = await response.blob();
      const fileName = sampleLink?.textContent.trim() || "defacto2.ans";
      const file = new File([blob], fileName, {
        type: blob.type || "application/octet-stream",
      });

      if (typeof DataTransfer !== "undefined") {
        const dt = new DataTransfer();
        dt.items.add(file);
        filePicker.files = dt.files;
      }

      if (scrollToTop) {
        window.scrollTo({ top: 0, behavior: "smooth" });
      }
      handleFile(file);
    } catch {
      if (scrollToTop && sampleLink) {
        window.location.assign(sampleLink.href);
      }
    } finally {
      loadingSample = false;
    }
  }

  if (sampleLink) {
    sampleLink.addEventListener("click", (e) => {
      if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
      e.preventDefault();
      loadSample(true);
    });
  }

  // Perform conversion
  async function triggerConvert() {
    if (!wasmReady || !currentFileBytes) return;

    clearStatus();
    previewLoading.classList.remove("hidden");

    // Allow the browser to render the loading overlay and spin before WASM blocks the thread
    await new Promise((resolve) => {
      setTimeout(resolve, 30);
    });

    const mode = document.querySelector('input[name="mode"]:checked')?.value || "vga";
    const options = {
      palette: document.getElementById("palette").value,
      baudRate: parseInt(document.getElementById("baudRate").value, 10),
      fps: parseInt(document.getElementById("fps").value, 10),
      delay: parseFloat(document.getElementById("delay").value) * 1000,
      cga: mode === "cga",
      amiga: mode === "topaz",
    };

    const startTime = performance.now();

    try {
      let webpBytes;
      let frameBytes = null;

      if (options.amiga && typeof globalThis.ansimate.frame === "function") {
        webpBytes = await globalThis.ansimate.frame(currentFileBytes, options);
      } else if (typeof globalThis.ansimate.convertWithFrame === "function") {
        const result = await globalThis.ansimate.convertWithFrame(currentFileBytes, options);
        webpBytes = result.webp;
        frameBytes = result.frame;
      } else {
        webpBytes = await globalThis.ansimate.convert(currentFileBytes, options);
      }

      const elapsed = ((performance.now() - startTime) / 1000).toFixed(2);

      if (activeBlobUrl) {
        URL.revokeObjectURL(activeBlobUrl);
      }
      const blob = new Blob([webpBytes], { type: "image/webp" });
      activeBlobUrl = URL.createObjectURL(blob);

      if (activeFrameBlobUrl) {
        URL.revokeObjectURL(activeFrameBlobUrl);
        activeFrameBlobUrl = null;
      }

      previewImage.src = activeBlobUrl;
      previewImage.classList.remove("hidden");
      previewPlaceholder.classList.add("hidden");

      metaInputSize.textContent = formatBytes(currentFileBytes.length);
      metaWebpSize.textContent = formatBytes(webpBytes.length);
      const playInfo = getWebpPlaytime(webpBytes);
      if (playInfo) {
        metaPlaytime.textContent = `${playInfo.durationSec}s (${playInfo.frames} frames)`;
      } else {
        metaPlaytime.textContent = "Static";
      }
      metaTime.textContent = `${elapsed}s`;
      downloadBtn.href = activeBlobUrl;
      downloadBtn.download = `${currentFileName}.webp`;
      downloadBtn.textContent = options.amiga
        ? "Download the image"
        : "Download the animation";

      if (frameBytes) {
        const frameBlob = new Blob([frameBytes], { type: "image/webp" });
        activeFrameBlobUrl = URL.createObjectURL(frameBlob);
        downloadFrameBtn.href = activeFrameBlobUrl;
        downloadFrameBtn.download = `${currentFileName}-frame.webp`;
        downloadFrameBtn.classList.remove("hidden");
      } else {
        downloadFrameBtn.classList.add("hidden");
        downloadFrameBtn.removeAttribute("href");
      }

      resultMeta.classList.remove("hidden");
    } catch (err) {
      showStatus("Conversion error: " + err.message, "error");
    } finally {
      previewLoading.classList.add("hidden");
    }
  }

  ansimateForm.addEventListener("submit", (e) => e.preventDefault());

  ansimateForm.addEventListener("change", () => {
    syncModeControls();
    if (currentFileBytes && wasmReady) {
      triggerConvert();
    }
  });

  ansimateForm.addEventListener("reset", () => {
    clearStatus();
    currentFileBytes = null;
    currentFileName = "ansimation";

    selectedFileInfo.classList.add("hidden");
    selectedFileInfo.textContent = "";

    previewLoading.classList.add("hidden");

    if (activeBlobUrl) {
      URL.revokeObjectURL(activeBlobUrl);
      activeBlobUrl = null;
    }
    if (activeFrameBlobUrl) {
      URL.revokeObjectURL(activeFrameBlobUrl);
      activeFrameBlobUrl = null;
    }
    previewImage.src = "";
    previewImage.classList.add("hidden");
    previewPlaceholder.classList.remove("hidden");
    resultMeta.classList.add("hidden");
    metaPlaytime.textContent = "-";
    downloadBtn.removeAttribute("href");
    downloadBtn.textContent = "Download the animation";
    downloadFrameBtn.classList.add("hidden");
    downloadFrameBtn.removeAttribute("href");
    setTimeout(syncModeControls, 0);
  });

  // Start initialization
  syncModeControls();
  initWasm();
})();
