/**
 * Monaco Editor Autocomplete Integration
 * Connects AI autocomplete service with Monaco Editor
 */

import autocompleteService from "./autocomplete-service.js";
import AutocompleteUI from "./autocomplete-ui.js";
import { AUTOCOMPLETE_CONFIG } from "./autocomplete-config.js";

class MonacoAutocompleteIntegration {
  constructor() {
    this.editor = null;
    this.service = autocompleteService;
    this.ui = null;
    this.currentSuggestion = null;
    this.debounceTimer = null;
    this.ghostTextWidget = null;
    this.isAccepting = false;
    this.lastCompletionTime = null;
  }

  /**
   * Initialize autocomplete for a Monaco editor instance
   * @param {monaco.editor.IStandaloneCodeEditor} editor - Monaco editor instance
   */
  async init(editor) {
    this.editor = editor;

    // Initialize UI
    this.ui = new AutocompleteUI(this.service);
    this.ui.init();

    // Start loading the model in the background
    this.service.initialize().catch((error) => {
      console.error("Failed to initialize autocomplete:", error);
    });

    // Set up editor event listeners
    this.setupEditorListeners();

    console.log("Monaco autocomplete integration initialized");
  }

  /**
   * Set up Monaco editor event listeners
   */
  setupEditorListeners() {
    if (!this.editor) return;

    // Listen for content changes
    this.editor.onDidChangeModelContent((e) => {
      // Clear any pending suggestion
      this.clearSuggestion();

      // Debounce autocomplete trigger
      if (this.debounceTimer) {
        clearTimeout(this.debounceTimer);
      }

      this.debounceTimer = setTimeout(() => {
        this.triggerAutocomplete();
      }, AUTOCOMPLETE_CONFIG.triggerDelay);
    });

    // Listen for cursor position changes
    this.editor.onDidChangeCursorPosition((e) => {
      // Clear suggestion if cursor moved away from suggestion position
      if (this.currentSuggestion && !this.isAccepting) {
        this.clearSuggestion();
      }
    });

    // Listen for key presses
    this.editor.onKeyDown((e) => {
      const monaco = window.monaco;

      // Tab key - accept suggestion
      if (e.keyCode === monaco.KeyCode.Tab && this.currentSuggestion) {
        e.preventDefault();
        e.stopPropagation();
        this.acceptSuggestion();
        return;
      }

      // Escape key - dismiss suggestion
      if (e.keyCode === monaco.KeyCode.Escape && this.currentSuggestion) {
        e.preventDefault();
        this.clearSuggestion();
        return;
      }
    });
  }

  /**
   * Trigger autocomplete suggestion
   */
  async triggerAutocomplete() {
    if (!this.service.isReady || !this.service.enabled) {
      return;
    }

    if (!this.editor) return;

    // Get current editor state
    const position = this.editor.getPosition();
    const model = this.editor.getModel();

    if (!position || !model) return;

    // Extract context
    const context = this.extractContext(position, model);

    // Skip if cursor is not at end of line (for now)
    const currentLine = model.getLineContent(position.lineNumber);
    if (position.column <= currentLine.length) {
      // There's text after cursor, skip autocomplete
      return;
    }

    // Skip if line is empty or only whitespace
    if (!context.currentLine.trim()) {
      return;
    }

    // Generate completion
    const startTime = performance.now();
    const completion = await this.service.generateCompletion(context);
    const latency = performance.now() - startTime;

    if (completion && completion.trim()) {
      this.lastCompletionTime = latency;
      this.showSuggestion(completion, position);
    }
  }

  /**
   * Extract code context for autocomplete
   * @param {monaco.Position} position - Current cursor position
   * @param {monaco.editor.ITextModel} model - Editor model
   * @returns {Object} Context object
   */
  extractContext(position, model) {
    const lineNumber = position.lineNumber;
    const column = position.column;

    // Get current line
    const currentLine = model.getLineContent(lineNumber);

    // Get previous lines (up to contextLines)
    const startLine = Math.max(
      1,
      lineNumber - AUTOCOMPLETE_CONFIG.contextLines
    );
    const previousLines = [];

    for (let i = startLine; i < lineNumber; i++) {
      previousLines.push(model.getLineContent(i));
    }

    // Get language from Monaco model
    const languageId = model.getLanguageId();

    return {
      language: languageId,
      previousLines,
      currentLine,
      cursorColumn: column - 1, // Monaco columns are 1-indexed
    };
  }

  /**
   * Show inline suggestion (ghost text)
   * @param {string} suggestion - The suggestion text
   * @param {monaco.Position} position - Position to show suggestion
   */
  showSuggestion(suggestion, position) {
    if (!this.editor) return;

    // Store current suggestion
    this.currentSuggestion = {
      text: suggestion,
      position: position,
    };

    // Create decorations for ghost text
    const decorations = this.editor.deltaDecorations(
      this.ghostTextWidget ? [this.ghostTextWidget] : [],
      [
        {
          range: new monaco.Range(
            position.lineNumber,
            position.column,
            position.lineNumber,
            position.column
          ),
          options: {
            after: {
              content: suggestion,
              inlineClassName: "autocomplete-ghost-text",
            },
          },
        },
      ]
    );

    this.ghostTextWidget = decorations[0];
  }

  /**
   * Accept the current suggestion
   */
  acceptSuggestion() {
    if (!this.currentSuggestion || !this.editor) {
      return;
    }

    this.isAccepting = true;

    const { text, position } = this.currentSuggestion;

    // Record metrics
    if (this.lastCompletionTime !== null) {
      this.service.recordCompletion(true, this.lastCompletionTime);
    }

    // Insert the suggestion text
    this.editor.executeEdits("autocomplete", [
      {
        range: new monaco.Range(
          position.lineNumber,
          position.column,
          position.lineNumber,
          position.column
        ),
        text: text,
      },
    ]);

    // Move cursor to end of inserted text
    const newPosition = new monaco.Position(
      position.lineNumber,
      position.column + text.length
    );
    this.editor.setPosition(newPosition);

    // Clear suggestion
    this.clearSuggestion();

    this.isAccepting = false;
  }

  /**
   * Clear current suggestion
   */
  clearSuggestion() {
    // Record dismissal if there was a suggestion
    if (
      this.currentSuggestion &&
      this.lastCompletionTime !== null &&
      !this.isAccepting
    ) {
      this.service.recordCompletion(false, this.lastCompletionTime);
    }

    if (this.ghostTextWidget && this.editor) {
      this.editor.deltaDecorations([this.ghostTextWidget], []);
      this.ghostTextWidget = null;
    }

    this.currentSuggestion = null;
    this.lastCompletionTime = null;
  }

  /**
   * Clean up
   */
  destroy() {
    if (this.debounceTimer) {
      clearTimeout(this.debounceTimer);
    }

    this.clearSuggestion();

    if (this.ui) {
      this.ui.destroy();
    }

    this.editor = null;
  }
}

// Create singleton instance
const monacoAutocomplete = new MonacoAutocompleteIntegration();

// Make available globally
window.monacoAutocomplete = monacoAutocomplete;

export default monacoAutocomplete;
