(() => {
  const entry = '/' + location.pathname.split('/')[1] + '/';
  async function checkAccess() {
    try {
      const response = await fetch('/api/access/status', {cache: 'no-store'});
      const status = await response.json();
      if (status.required && !status.authorized) {
        location.replace('/access/?next=' + encodeURIComponent(entry));
      }
    } catch (error) {
      // The next check retries after a temporary network failure.
    }
  }
  checkAccess();
  window.addEventListener('pageshow', checkAccess);
  setInterval(checkAccess, 15000);
})();
