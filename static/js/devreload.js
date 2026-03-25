(function () {
  'use strict';

  var es = new EventSource('/dev/reload');
  var connected = false;

  es.onopen = function () {
    // if (connected) {
    //   // Reconnected after a drop — server has restarted.
    //   location.reload();
    // }
    connected = true;
  };

  es.onerror = function () {
    // Connection error (e.g., server down) — will attempt to reconnect.

    if (connected) {
        setTimeout(function() {
            location.reload();
        }, 100);
    }
  };
}());
