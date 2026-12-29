/*
  The Copy buttons beside the lines that install Rootwell, and nothing else.

  A command box exists so its text can be run somewhere else, so pressing Copy
  puts that text on the clipboard. What is copied is the text of the element on
  the screen, never a second string kept beside it: a page that copies something
  other than what it shows is how a command pasted into a terminal runs
  something its reader never saw.

  The buttons are hidden until this file has run, because without it they would
  do nothing. The lines can then be selected by hand, as they can be here too.
  It reads nothing from the clipboard, asks for nothing and keeps nothing.
*/

"use strict";

(function () {
  async function copy(button) {
    const source = document.getElementById(button.dataset.copy);
    if (!source) return;
    try {
      await window.navigator.clipboard.writeText(source.textContent);
      button.textContent = "Copied";
    } catch {
      // Refused by the browser. The text is selected instead, so one keystroke
      // still copies it.
      const range = document.createRange();
      range.selectNodeContents(source);
      const selection = window.getSelection();
      selection.removeAllRanges();
      selection.addRange(range);
      button.textContent = "Selected";
    }
    window.setTimeout(() => { button.textContent = "Copy"; }, 1500);
  }

  for (const button of document.querySelectorAll("button[data-copy]")) {
    button.hidden = false;
    button.addEventListener("click", () => copy(button));
  }
})();
