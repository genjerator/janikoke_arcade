// Janikoke Arcade — minimal progressive enhancement.
// The only scripted behaviour is the decorative ZX Spectrum loading screen
// and (optionally) Google Analytics bootstrapping.
// Everything else on the site works without JavaScript.

// Google Analytics 4: initialise only if the layout published a measurement id
// via <meta name="ga-id">. Kept out of the HTML as an inline script so the CSP
// needs no nonce; the gtag.js loader tag is same-policy (googletagmanager.com).
(function () {
  "use strict";
  var tag = document.querySelector('meta[name="ga-id"]');
  var id = tag && tag.getAttribute("content");
  if (!id) return;
  window.dataLayer = window.dataLayer || [];
  function gtag() { window.dataLayer.push(arguments); }
  window.gtag = gtag;
  gtag("js", new Date());
  gtag("config", id);
})();

(function () {
  "use strict";

  var loader = document.getElementById("zx-loader");
  if (!loader) return;

  var root = document.documentElement;
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  var seen = false;
  try {
    seen = sessionStorage.getItem("arcadeBooted") === "1";
  } catch (e) {
    // sessionStorage may be unavailable (private mode); treat as not seen.
  }

  function dismiss() {
    loader.classList.add("zx-loader--done");
    root.classList.remove("is-booting");
    // Remove from the DOM after the fade so it never traps focus.
    window.setTimeout(function () {
      if (loader && loader.parentNode) loader.parentNode.removeChild(loader);
    }, 450);
  }

  // Skip the show entirely for repeat visits or reduced-motion users.
  if (reduced || seen) {
    dismiss();
    return;
  }

  root.classList.add("is-booting");
  try {
    sessionStorage.setItem("arcadeBooted", "1");
  } catch (e) {}

  var MIN_SHOW = 2200; // honour the retro beat without blocking real content
  var start = Date.now();

  function finish() {
    var elapsed = Date.now() - start;
    var wait = Math.max(0, MIN_SHOW - elapsed);
    window.setTimeout(dismiss, wait);
  }

  if (document.readyState === "complete") {
    finish();
  } else {
    window.addEventListener("load", finish, { once: true });
  }

  // Safety net: never let the overlay linger.
  window.setTimeout(dismiss, 5000);
})();
