/**
 * Autocomplete UI Manager
 * Handles visual feedback, status indicators, and user controls
 */

class AutocompleteUI {
  constructor(service) {
    this.service = service;
    this.statusElement = null;
    this.iconElement = null;
    this.textElement = null;
    this.toggleButton = null;
    this.progressBar = null;
    this.loadingModal = null;

    // Listen to service events
    this.service.on("statusChange", (status) => this.updateStatus(status));
    this.service.on("progress", (progress) => this.updateProgress(progress));
    this.service.on("error", (error) => this.showError(error));
  }

  /**
   * Initialize UI elements
   * Creates and injects autocomplete status UI into the page
   */
  init() {
    // Create status indicator in header
    this.createStatusIndicator();

    // Create loading modal for first-time setup
    this.createLoadingModal();

    // Update initial state
    this.updateStatus(this.service.getStatus().state);
  }

  /**
   * Create status indicator element
   */
  createStatusIndicator() {
    const header = document.querySelector("header");
    if (!header) return;

    // Find the chat toggle button as insertion point
    const chatToggle = document.getElementById("chat-toggle");
    if (!chatToggle) return;

    // Create status container
    const statusContainer = document.createElement("div");
    statusContainer.id = "autocomplete-status";
    statusContainer.className =
      "flex items-center gap-2 px-3 py-1.5 bg-white/5 border border-white/10 text-xs";

    statusContainer.innerHTML = `
      <span id="autocomplete-icon" class="text-sm">🤖</span>
      <span id="autocomplete-text" class="text-white/70 font-semibold tracking-wide uppercase">AI</span>
      <button id="toggle-autocomplete" class="ml-1 text-white/40 hover:text-white/70 transition-colors" title="Toggle AI Autocomplete">
        <svg xmlns="http://www.w3.org/2000/svg" width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="12" cy="12" r="10"></circle>
          <line id="toggle-line" x1="12" y1="8" x2="12" y2="16"></line>
          <line id="toggle-cross" class="hidden" x1="8" y1="12" x2="16" y2="12"></line>
        </svg>
      </button>
    `;

    // Insert before chat toggle
    chatToggle.parentNode.insertBefore(statusContainer, chatToggle);

    // Create divider
    const divider = document.createElement("div");
    divider.className = "h-4 w-px bg-white/10";
    chatToggle.parentNode.insertBefore(divider, chatToggle);

    // Store references
    this.statusElement = statusContainer;
    this.iconElement = document.getElementById("autocomplete-icon");
    this.textElement = document.getElementById("autocomplete-text");
    this.toggleButton = document.getElementById("toggle-autocomplete");

    // Add toggle click handler
    this.toggleButton.addEventListener("click", () => {
      const newState = this.service.toggle();
      this.updateToggleButton(newState);

      // Show feedback
      this.textElement.textContent = newState ? "Enabled" : "Disabled";
      setTimeout(() => {
        this.updateStatus(this.service.getStatus().state);
      }, 1000);
    });
  }

  /**
   * Create loading modal for model download
   */
  createLoadingModal() {
    const modal = document.createElement("div");
    modal.id = "autocomplete-loading-modal";
    modal.className =
      "hidden fixed inset-0 bg-black/80 backdrop-blur-sm z-50 flex items-center justify-center";

    modal.innerHTML = `
      <div class="bg-zinc-900 border border-white/10 rounded-lg p-6 max-w-md w-full mx-4">
        <div class="flex items-center gap-3 mb-4">
          <div class="animate-spin">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
            </svg>
          </div>
          <h3 class="text-white font-semibold text-lg">Initializing AI Autocomplete</h3>
        </div>
        
        <p class="text-white/60 text-sm mb-4">
          Downloading AI model (~1GB). This only happens once and will be cached in your browser.
        </p>
        
        <div class="mb-2">
          <div class="flex justify-between text-xs text-white/40 mb-1">
            <span id="autocomplete-progress-file">Preparing...</span>
            <span id="autocomplete-progress-percent">0%</span>
          </div>
          <div class="w-full bg-white/10 rounded-full h-2 overflow-hidden">
            <div id="autocomplete-progress-bar" class="bg-gradient-to-r from-violet-500 to-fuchsia-500 h-full transition-all duration-300" style="width: 0%"></div>
          </div>
        </div>
        
        <p class="text-white/40 text-xs mt-4">
          You can close this and continue working. The model will load in the background.
        </p>
        
        <button id="autocomplete-close-modal" class="mt-4 px-4 py-2 bg-white/10 hover:bg-white/20 text-white text-sm rounded transition-colors w-full">
          Continue in Background
        </button>
      </div>
    `;

    document.body.appendChild(modal);
    this.loadingModal = modal;
    this.progressBar = document.getElementById("autocomplete-progress-bar");

    // Close button handler
    document
      .getElementById("autocomplete-close-modal")
      .addEventListener("click", () => {
        this.hideLoadingModal();
      });
  }

  /**
   * Update status indicator
   * @param {string} status - Current status (loading, ready, error, disabled)
   */
  updateStatus(status) {
    if (!this.statusElement) return;

    // Clear any existing click handlers
    this.statusElement.onclick = null;
    this.statusElement.style.cursor = "default";

    // Update icon and text based on status
    switch (status) {
      case "loading":
        this.iconElement.textContent = "⏳";
        this.textElement.textContent = "Loading";
        this.textElement.className =
          "text-amber-400 font-semibold tracking-wide uppercase animate-pulse";
        this.statusElement.className =
          "flex items-center gap-2 px-3 py-1.5 bg-amber-500/10 border border-amber-500/20 text-xs";
        this.showLoadingModal();
        break;

      case "ready":
        this.iconElement.textContent = "🤖";
        this.textElement.textContent = "Ready";
        this.textElement.className =
          "text-emerald-400 font-semibold tracking-wide uppercase";
        this.statusElement.className =
          "flex items-center gap-2 px-3 py-1.5 bg-emerald-500/10 border border-emerald-500/20 text-xs";
        this.hideLoadingModal();
        this.updateToggleButton(true);
        break;

      case "error":
        this.iconElement.textContent = "⚠️";
        this.textElement.textContent = "Error";
        this.textElement.className =
          "text-red-400 font-semibold tracking-wide uppercase";
        this.statusElement.className =
          "flex items-center gap-2 px-3 py-1.5 bg-red-500/10 border border-red-500/20 text-xs cursor-pointer hover:bg-red-500/20 transition-colors";
        this.statusElement.title = this.service.error || "Unknown error - Click to retry";
        this.statusElement.style.cursor = "pointer";
        
        // Add click handler to retry on error
        this.statusElement.onclick = () => {
          console.log("Retrying autocomplete initialization...");
          this.service.retry().catch(err => {
            console.error("Retry failed:", err);
          });
        };
        
        this.hideLoadingModal();
        break;

      case "disabled":
        this.iconElement.textContent = "🤖";
        this.textElement.textContent = "Disabled";
        this.textElement.className =
          "text-white/40 font-semibold tracking-wide uppercase";
        this.statusElement.className =
          "flex items-center gap-2 px-3 py-1.5 bg-white/5 border border-white/10 text-xs";
        this.updateToggleButton(false);
        break;

      default:
        this.iconElement.textContent = "🤖";
        this.textElement.textContent = "AI";
        this.textElement.className =
          "text-white/70 font-semibold tracking-wide uppercase";
        this.statusElement.className =
          "flex items-center gap-2 px-3 py-1.5 bg-white/5 border border-white/10 text-xs";
    }
  }

  /**
   * Update toggle button appearance
   * @param {boolean} enabled - Whether autocomplete is enabled
   */
  updateToggleButton(enabled) {
    const toggleLine = document.getElementById("toggle-line");
    const toggleCross = document.getElementById("toggle-cross");

    if (enabled) {
      toggleLine.classList.remove("hidden");
      toggleCross.classList.add("hidden");
    } else {
      toggleLine.classList.add("hidden");
      toggleCross.classList.remove("hidden");
    }
  }

  /**
   * Update loading progress
   * @param {Object} progress - Progress information {percent, file}
   */
  updateProgress(progress) {
    if (!this.progressBar) return;

    this.progressBar.style.width = `${progress.percent}%`;

    const fileElement = document.getElementById("autocomplete-progress-file");
    const percentElement = document.getElementById(
      "autocomplete-progress-percent"
    );

    if (fileElement) {
      fileElement.textContent = progress.file || "Loading...";
    }

    if (percentElement) {
      percentElement.textContent = `${progress.percent}%`;
    }
  }

  /**
   * Show loading modal
   */
  showLoadingModal() {
    if (this.loadingModal) {
      this.loadingModal.classList.remove("hidden");
    }
  }

  /**
   * Hide loading modal
   */
  hideLoadingModal() {
    if (this.loadingModal) {
      this.loadingModal.classList.add("hidden");
    }
  }

  /**
   * Show error message
   * @param {string} message - Error message
   */
  showError(message) {
    console.error("Autocomplete error:", message);

    // Could show a toast notification here
    // For now, just update the status tooltip
    if (this.statusElement) {
      this.statusElement.title = message;
    }
  }

  /**
   * Clean up UI elements
   */
  destroy() {
    if (this.statusElement) {
      this.statusElement.remove();
    }

    if (this.loadingModal) {
      this.loadingModal.remove();
    }
  }
}

export default AutocompleteUI;
