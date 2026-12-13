export type Route =
  | { name: 'hub' }
  | { name: 'album' }
  | { name: 'join'; code: string }
  | { name: 'tree'; treeId: string };

function parsePath(pathname: string): Route {
  const clean = pathname.replace(/\/+$/, '') || '/';

  const joinMatch = clean.match(/^\/join\/([^/]+)$/);
  if (joinMatch) {
    return { name: 'join', code: decodeURIComponent(joinMatch[1]) };
  }

  const treeMatch = clean.match(/^\/tree\/([^/]+)$/);
  if (treeMatch) {
    return { name: 'tree', treeId: decodeURIComponent(treeMatch[1]) };
  }

  if (clean === '/album') {
    return { name: 'album' };
  }

  return { name: 'hub' };
}

class Router {
  current = $state<Route>(parsePath(window.location.pathname));

  constructor() {
    window.addEventListener('popstate', () => {
      this.current = parsePath(window.location.pathname);
    });
  }

  navigate(path: string, replace = false): void {
    if (replace) {
      window.history.replaceState(null, '', path);
    } else {
      window.history.pushState(null, '', path);
    }
    this.current = parsePath(window.location.pathname);
  }
}

export const router = new Router();
