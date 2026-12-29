function createArtistCard(artist, background, selectArtist) {
  const card = document.createElement('div');
  card.className = 'ag-card';

  const fallback = document.createElement('div');
  fallback.className = 'ag-av';
  fallback.style.background = background;
  fallback.textContent = artist.artist.charAt(0);
  if (artist.hasAvatar) {
    const image = document.createElement('img');
    image.className = 'ag-av';
    image.alt = '';
    const path = '/singer/' + encodeURIComponent(artist.artist) + '.';
    const formats = ['webp', 'png', 'jpg'];
    let index = 0;
    image.addEventListener('error', () => {
      index++;
      if (index < formats.length) image.src = path + formats[index];
      else image.replaceWith(fallback);
    });
    card.appendChild(image);
    image.src = path + formats[index];
  } else {
    card.appendChild(fallback);
  }

  const name = document.createElement('div');
  name.className = 'ag-name';
  name.textContent = artist.artist;
  const count = document.createElement('div');
  count.className = 'ag-cnt';
  count.textContent = `${artist.count}首`;
  card.appendChild(name);
  card.appendChild(count);
  card.addEventListener('click', () => selectArtist(artist.artist));
  return card;
}

function renderCatalogCategory(box, songs, field, selected, emptyMessage, select, clear) {
  const counts = new Map();
  songs.forEach(song => {
    const value = (song[field] || '').trim();
    if (value) counts.set(value, (counts.get(value) || 0) + 1);
  });
  box.textContent = '';
  if (!counts.size) {
    const empty = document.createElement('div');
    empty.className = 'cat-empty-tip';
    empty.textContent = emptyMessage;
    box.appendChild(empty);
    return;
  }

  const all = document.createElement('div');
  all.className = 'cat-chip' + (selected ? '' : ' sel');
  all.textContent = '全部';
  all.addEventListener('click', () => clear(field));
  box.appendChild(all);

  [...counts].sort((a, b) => b[1] - a[1]).forEach(([value, count]) => {
    const chip = document.createElement('div');
    chip.className = 'cat-chip' + (selected === value ? ' sel' : '');
    chip.textContent = value;
    const badge = document.createElement('span');
    badge.className = 'cnt';
    badge.textContent = count;
    chip.appendChild(badge);
    chip.addEventListener('click', () => select(field, value));
    box.appendChild(chip);
  });
}

function normaliseCatalogEQ(values, bandCount) {
  const gains = Array.isArray(values) ? values : [];
  return Array.from({length: bandCount}, (_, index) => {
    const value = gains[index];
    const number = typeof value === 'number' || typeof value === 'string' ? Number(value) : 0;
    return Number.isFinite(number) ? Math.max(-12, Math.min(12, number)) : 0;
  });
}

function readCatalogEQ(bandCount) {
  try {
    return normaliseCatalogEQ(JSON.parse(localStorage.getItem('ktv_eq') || 'null'), bandCount);
  } catch (error) {
    return normaliseCatalogEQ(null, bandCount);
  }
}
