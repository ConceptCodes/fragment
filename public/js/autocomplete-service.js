/**
 * AI-powered Code Autocomplete Service
 * Uses Transformers.js with WebGPU acceleration and Qwen2.5-Coder-1.5B model
 */

import { AUTOCOMPLETE_CONFIG } from "./autocomplete-config.js";
import {
  buildCompletionPrompt,
  extractCompletion,
  postProcessCompletion,
} from "./prompt-builder.js";

class AutocompleteService {
  constructor() {
    this.pipeline = null;
    this.isLoading = false;
    this.isReady = false;
    this.error = null;
    this.loadingProgress = 0;

    // Load enabled state from localStorage
    const savedEnabled = localStorage.getItem("fragment-autocomplete-enabled");
    this.enabled =
      savedEnabled !== null
        ? savedEnabled === "true"
        : AUTOCOMPLETE_CONFIG.enabledByDefault;

    // Completion metrics
    this.metrics = this.loadMetrics();

    // Listeners for status changes
    this.listeners = {
      statusChange: [],
      progress: [],
      error: [],
    };
  }

  /**
   * Load metrics from localStorage
   */
  loadMetrics() {
    try {
      const saved = localStorage.getItem("fragment-autocomplete-metrics");
      return saved
        ? JSON.parse(saved)
        : {
            totalCompletions: 0,
            acceptedCompletions: 0,
            dismissedCompletions: 0,
            totalLatency: 0,
            averageLatency: 0,
            lastUsed: null,
          };
    } catch {
      return {
        totalCompletions: 0,
        acceptedCompletions: 0,
        dismissedCompletions: 0,
        totalLatency: 0,
        averageLatency: 0,
        lastUsed: null,
      };
    }
  }

  /**
   * Save metrics to localStorage
   */
  saveMetrics() {
    try {
      localStorage.setItem(
        "fragment-autocomplete-metrics",
        JSON.stringify(this.metrics)
      );
    } catch (error) {
      console.warn("Failed to save metrics:", error);
    }
  }

  /**
   * Record a completion event
   */
  recordCompletion(accepted, latency) {
    this.metrics.totalCompletions++;
    if (accepted) {
      this.metrics.acceptedCompletions++;
    } else {
      this.metrics.dismissedCompletions++;
    }
    this.metrics.totalLatency += latency;
    this.metrics.averageLatency =
      this.metrics.totalLatency / this.metrics.totalCompletions;
    this.metrics.lastUsed = new Date().toISOString();
    this.saveMetrics();
  }

  /**
   * Get completion statistics
   */
  getMetrics() {
    return {
      ...this.metrics,
      acceptanceRate:
        this.metrics.totalCompletions > 0
          ? (
              (this.metrics.acceptedCompletions /
                this.metrics.totalCompletions) *
              100
            ).toFixed(1)
          : 0,
    };
  }

  /**
   * Check if WebGPU is available in the browser
   * @returns {boolean} True if WebGPU is supported
   */
  async checkWebGPUSupport() {
    if (!navigator.gpu) {
      return false;
    }

    try {
      const adapter = await navigator.gpu.requestAdapter();
      return adapter !== null;
    } catch (error) {
      console.error("WebGPU check failed:", error);
      return false;
    }
  }

  /**
   * Initialize the autocomplete service and load the model
   * @returns {Promise<boolean>} True if initialization successful
   */
  async initialize() {
    if (this.isReady) {
      console.log("Autocomplete service already initialized");
      return true;
    }

    if (this.isLoading) {
      console.log("Autocomplete service is already loading");
      return false;
    }

    this.isLoading = true;
    this.notifyStatusChange("loading");

    try {
      // Check WebGPU support
      const hasWebGPU = await this.checkWebGPUSupport();
      const device = hasWebGPU ? AUTOCOMPLETE_CONFIG.device : "cpu";
      
      console.log(`Using device: ${device} ${hasWebGPU ? '(WebGPU)' : '(CPU fallback)'}`);

      // Dynamically import Transformers.js
      console.log("Loading Transformers.js...");
      const { pipeline, env } = await import(
        "https://cdn.jsdelivr.net/npm/@xenova/transformers@latest"
      );

      // Configure environment
      env.allowLocalModels = false;
      env.allowRemoteModels = true;

      console.log(`Loading model: ${AUTOCOMPLETE_CONFIG.modelId}...`);
      console.log("This may take a while on first load (~1GB download)");

      // Load the text-generation pipeline with progress tracking
      this.pipeline = await pipeline(
        "text-generation",
        AUTOCOMPLETE_CONFIG.modelId,
        {
          device: device,
          dtype: AUTOCOMPLETE_CONFIG.dtype,
          progress_callback: (progress) => {
            if (progress.status === "progress") {
              const percent = Math.round(
                (progress.loaded / progress.total) * 100
              );
              this.loadingProgress = percent;
              this.notifyProgress(percent, progress.file);
              console.log(`Loading ${progress.file}: ${percent}%`);
            }
          },
        }
      );

      this.isLoading = false;
      this.isReady = true;
      this.error = null;

      console.log("Autocomplete model loaded successfully!");
      this.notifyStatusChange("ready");

      // Warm up the model with a simple completion
      await this.warmup();

      return true;
    } catch (error) {
      console.error("Failed to initialize autocomplete:", error);
      this.error = error.message;
      this.isLoading = false;
      this.isReady = false;
      this.notifyStatusChange("error");
      this.notifyError(error.message);
      return false;
    }
  }

  /**
   * Warm up the model with a simple completion
   * This helps reduce latency for the first real completion
   */
  async warmup() {
    if (!this.isReady) return;

    console.log("Warming up model...");
    try {
      const warmupPrompt = `<|im_start|>system
You are a code completion assistant.<|im_end|>
<|im_start|>user
Complete: const x = <|im_end|>
<|im_start|>assistant`;

      await this.pipeline(warmupPrompt, {
        max_new_tokens: 5,
        temperature: 0.2,
        do_sample: false,
      });

      console.log("Model warmed up");
    } catch (error) {
      console.warn("Model warmup failed:", error);
    }
  }

  /**
   * Generate a code completion
   * @param {Object} context - Code context for completion
   * @param {string} context.language - Programming language
   * @param {string[]} context.previousLines - Lines of code before cursor
   * @param {string} context.currentLine - Current line content
   * @param {number} context.cursorColumn - Cursor column position
   * @returns {Promise<string|null>} The completion text or null if failed
   */
  async generateCompletion(context) {
    if (!this.isReady) {
      console.warn("Autocomplete model not ready");
      return null;
    }

    if (!this.enabled) {
      return null;
    }

    try {
      // Build the prompt
      const prompt = buildCompletionPrompt(context);

      // Generate completion
      const startTime = performance.now();

      const output = await this.pipeline(prompt, {
        max_new_tokens: AUTOCOMPLETE_CONFIG.maxTokens,
        temperature: AUTOCOMPLETE_CONFIG.temperature,
        top_p: AUTOCOMPLETE_CONFIG.topP,
        repetition_penalty: AUTOCOMPLETE_CONFIG.repetitionPenalty,
        do_sample: true,
        return_full_text: false,
      });

      const endTime = performance.now();
      const latency = Math.round(endTime - startTime);

      console.log(`Completion generated in ${latency}ms`);

      // Extract completion text
      const generatedText = output[0].generated_text;

      // Clean up and post-process
      const currentPrefix = context.currentLine.substring(
        0,
        context.cursorColumn
      );
      let completion = extractCompletion(generatedText, currentPrefix);
      completion = postProcessCompletion(completion, context.language);

      return completion || null;
    } catch (error) {
      console.error("Completion generation failed:", error);
      return null;
    }
  }

  /**
   * Get current service status
   */
  getStatus() {
    let state = "disabled";
    if (this.isLoading) state = "loading";
    else if (this.isReady) state = "ready";
    else if (this.error) state = "error";

    return {
      state,
      enabled: this.enabled,
      error: this.error,
      loadingProgress: this.loadingProgress,
    };
  }

  /**
   * Retry initialization after an error
   */
  async retry() {
    if (this.isLoading) {
      console.log("Autocomplete service is already loading");
      return false;
    }

    // Clear previous error
    this.error = null;
    this.notifyStatusChange("loading");
    
    console.log("Retrying autocomplete initialization...");
    return await this.initialize();
  }

  /**
   * Disable autocomplete
   */
  disable() {
    this.enabled = false;
    localStorage.setItem("fragment-autocomplete-enabled", "false");
    this.notifyStatusChange("disabled");
  }

  /**
   * Toggle autocomplete on/off
   * @returns {boolean} New enabled state
   */
  toggle() {
    this.enabled = !this.enabled;
    localStorage.setItem(
      "fragment-autocomplete-enabled",
      this.enabled.toString()
    );
    this.notifyStatusChange(
      this.enabled && this.isReady ? "ready" : "disabled"
    );
    return this.enabled;
  }

  /**
   * Clean up resources
   */
  async destroy() {
    if (this.pipeline) {
      // Note: Transformers.js doesn't have explicit cleanup
      // The browser will handle memory management
      this.pipeline = null;
    }

    this.isReady = false;
    this.isLoading = false;
    this.notifyStatusChange("destroyed");
  }

  // Event listener methods
  on(event, callback) {
    if (this.listeners[event]) {
      this.listeners[event].push(callback);
    }
  }

  off(event, callback) {
    if (this.listeners[event]) {
      this.listeners[event] = this.listeners[event].filter(
        (cb) => cb !== callback
      );
    }
  }

  notifyStatusChange(status) {
    this.listeners.statusChange.forEach((callback) => callback(status));
  }

  notifyProgress(percent, file) {
    this.listeners.progress.forEach((callback) => callback({ percent, file }));
  }

  notifyError(message) {
    this.listeners.error.forEach((callback) => callback(message));
  }

  /**
   * Get current service status
   * @returns {Object} Status information
   */
  getStatus() {
    let state = "idle";

    if (this.isLoading) state = "loading";
    else if (this.error) state = "error";
    else if (!this.enabled) state = "disabled";
    else if (this.isReady) state = "ready";

    return {
      state,
      enabled: this.enabled,
      ready: this.isReady,
      loading: this.isLoading,
      error: this.error,
      progress: this.loadingProgress,
    };
  }
}

// Create and export singleton instance
const autocompleteService = new AutocompleteService();

// Make available globally
window.autocompleteService = autocompleteService;

export default autocompleteService;
