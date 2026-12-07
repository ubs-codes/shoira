export function ageToGroup(age) {
  const n = Number(age);
  if (!n || n <= 35) return 'young';
  if (n <= 55) return 'adult';
  return 'senior';
}

export function applyAgeTheme(age) {
  const group = ageToGroup(age);
  if (typeof document !== 'undefined') {
    document.documentElement.setAttribute('data-age-group', group);
  }
  return group;
}
