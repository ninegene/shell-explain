// Puts the command cards in a random order that favours popular commands.
//
// The page is built in the fixed order (popularity tier, then name), which is
// what it shows without JavaScript, to search engines and with ?order=popularity.
// Here the cards are reordered in the browser, on every view: a weighted shuffle
// (the same one as catalog.ShuffleByPopularity in Go, with the weights the Go
// catalog exports in data-shuffle). The grid is hidden while this happens, with
// visibility, so it keeps its space and the page never jumps or flashes the old
// order. This is an external, blocking script because the site's
// Content-Security-Policy allows no inline scripts.
//
// ?order=popularity keeps the fixed order. ?seed=N makes the shuffle repeatable
// (used by the tests).
(function () {
  var root = document.documentElement;
  root.classList.add('shuffle-pending');
  function mulberry32(a) {
    return function () {
      a = (a + 0x6d2b79f5) | 0;
      var t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }
  function run() {
    try {
      var grid = document.querySelector('[data-shuffle]');
      if (!grid) return;
      var params = new URLSearchParams(location.search);
      var fixed = params.get('order') === 'popularity';
      if (!fixed) {
        var weights = grid.getAttribute('data-shuffle').split(',').map(Number);
        var seed = params.get('seed');
        var random = /^\d+$/.test(seed || '') ? mulberry32(+seed) : Math.random;
        var keyed = Array.prototype.map.call(grid.children, function (card) {
          var w = weights[Number(card.getAttribute('data-tier')) - 1] || 1;
          // Efraimidis–Spirakis: sort by -ln(u)/weight, u in (0, 1].
          return { card: card, key: -Math.log(1 - random()) / w };
        });
        keyed.sort(function (a, b) {
          return a.key - b.key;
        });
        keyed.forEach(function (item) {
          grid.appendChild(item.card);
        });
      }
      var text = document.querySelector('[data-order-text]');
      var toggle = document.querySelector('[data-order-toggle]');
      if (text && toggle) {
        text.textContent = fixed
          ? 'Sorted by popularity, then name.'
          : 'Shuffled on every visit, popular commands first.';
        toggle.textContent = fixed ? 'Shuffle' : 'Sort by popularity';
        toggle.hidden = false;
        toggle.addEventListener('click', function (event) {
          event.preventDefault();
          var url = new URL(location.href);
          url.searchParams.delete('seed');
          if (fixed) url.searchParams.delete('order');
          else url.searchParams.set('order', 'popularity');
          location.assign(url);
        });
      }
    } finally {
      root.classList.remove('shuffle-pending');
    }
  }
  if (document.readyState === 'loading')
    document.addEventListener('DOMContentLoaded', run);
  else run();
})();
