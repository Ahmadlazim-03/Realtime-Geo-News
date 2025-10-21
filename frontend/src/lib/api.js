// Fetch ke backend
export async function fetchNewsGeoJSON() {
  const res = await fetch('/api/news.geojson');
  return res.json();
}
