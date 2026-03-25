(function () {
  'use strict';

  var es = new EventSource('/dev/reload');
  var connected = false;

  es.onopen = function () {
    if (connected) {
      // Reconnected after a drop — server has restarted.
      location.reload();
    }
    connected = true;
  };

  es.onmessage = function (event) {
    console.log('Received reload message:', event.data);
  };

}());
