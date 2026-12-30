window.GALLERY = {
 "title": "PenguinSpace UI gallery",
 "lede": "Every page and reachable state of the PenguinSpace frontend as it renders today, with the Wails backend replaced by fixed mock data, in light and dark, at 1440 x 900 and compact sizes. Last section: the proposed M7 developer-cache screens.",
 "regenerate": [
  "Throwaway harness (not committed): vite build of frontend/ with src/backend.ts resolved to a mock; shoot.py patched to answer http://gallery.invalid from that build (no server)",
  "uvx --from playwright --with pillow python -I <frontdoor-ui-gallery>/scripts/shoot.py render docs/ui-review/gallery.json"
 ],
 "generated": "2026-12-31",
 "commit": "486eede",
 "storageKey": "penguinspace-ui-gallery",
 "views": {
  "home": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "Home",
   "short": "Home",
   "source": "frontend/src/App.vue",
   "opens": "First page after launch; sidebar Home.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "developer-tools": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "Developer Tools",
   "short": "Dev tools",
   "source": "frontend/src/App.vue",
   "opens": "Sidebar Developer Tools. Cards are frontend/src/components/ProviderCard.vue.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "containers": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "Containers & WSL",
   "short": "Containers",
   "source": "frontend/src/App.vue",
   "opens": "Sidebar Containers & WSL, or View WSL on Home.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "projects": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "Projects",
   "short": "Projects",
   "source": "frontend/src/App.vue",
   "opens": "Sidebar Projects.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "history": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "History",
   "short": "History",
   "source": "frontend/src/App.vue",
   "opens": "Sidebar History.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "settings": {
   "clock": "2026-08-20T10:30:00",
   "settle": 1500,
   "title": "Settings",
   "short": "Settings",
   "source": "frontend/src/App.vue",
   "opens": "Sidebar Settings, or Open Settings on Projects.",
   "size": [
    1440,
    900
   ],
   "url": "/"
  },
  "m7": {
   "clock": "2026-08-20T10:30:00",
   "settle": 400,
   "title": "M7 proposal (design mock, not the app)",
   "short": "M7 proposal",
   "source": "proposal/m7-developer-caches.html",
   "opens": "Proposed replacement for Developer Tools in M7.",
   "url": "/__proposal/m7-developer-caches.html",
   "size": [
    1440,
    900
   ]
  }
 },
 "states": [
  {
   "id": "home-connecting",
   "view": "home",
   "state": "connecting",
   "title": "Connecting",
   "how": "The first frame while the Dashboard call is still pending.",
   "note": "Settings have not loaded, so no data-theme is set and the light shot is dark too; the sidebar footer reads Connecting to the local service.",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 55
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 55
   }
  },
  {
   "id": "home-loading",
   "view": "home",
   "state": "loading",
   "title": "Checking developer tools",
   "how": "Launch, while developer tool discovery is still running.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 59
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 60
   }
  },
  {
   "id": "home-first-run",
   "view": "home",
   "state": "first-run",
   "title": "First run",
   "how": "No workspace root, no history, Docker and WSL not installed.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 55
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 56
   }
  },
  {
   "id": "home-typical",
   "view": "home",
   "state": "typical",
   "title": "Typical launch",
   "how": "Launch with a workspace root, Docker, WSL and history, before anything is inspected.",
   "note": "In light theme the Backend-owned execution status and the empty-state text are rgb(181,195,213) on a near-white surface; the VHDX boundary note stays a dark block.",
   "actions": [],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1236,
    "kb": 67
   },
   "dark": {
    "w": 1440,
    "h": 1236,
    "kb": 66
   }
  },
  {
   "id": "home-filled",
   "view": "home",
   "state": "typical",
   "title": "After inspections",
   "how": "Four providers inspected and one project measured, then back to Home.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Inspect npm cache",
    "click Inspect uv cache",
    "click Inspect NuGet HTTP cache",
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "click Home"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1377,
    "kb": 70
   },
   "dark": {
    "w": 1440,
    "h": 1377,
    "kb": 69
   }
  },
  {
   "id": "home-filled-1008",
   "view": "home",
   "state": "typical",
   "title": "After inspections, 1008 x 700",
   "how": "Same as After inspections in a compact window.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Inspect npm cache",
    "click Inspect uv cache",
    "click Inspect NuGet HTTP cache",
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "click Home"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 24
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 23
   }
  },
  {
   "id": "home-filled-720",
   "view": "home",
   "state": "typical",
   "title": "After inspections, 720 x 600",
   "how": "Same as After inspections in a narrow window.",
   "note": "Below 760 px the sidebar collapses to icons, but the brand mark becomes a thin pill and the filter field shows only Prc of its placeholder.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Inspect npm cache",
    "click Inspect uv cache",
    "click Inspect NuGet HTTP cache",
    "click Home"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    720,
    600
   ],
   "light": {
    "w": 720,
    "h": 600,
    "kb": 13
   },
   "dark": {
    "w": 720,
    "h": 600,
    "kb": 12
   }
  },
  {
   "id": "dev-typical",
   "view": "developer-tools",
   "state": "typical",
   "title": "Detected tools",
   "how": "Five available providers, one needing configuration, the rest unavailable.",
   "note": "Every card carries an M2 PROVIDER SLICE eyebrow and its own accent-coloured primary button. In light theme the pnpm notice title is rgb(16,24,40) on rgb(24,43,49), so it is unreadable.",
   "actions": [
    "click Developer Tools"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1436,
    "kb": 65
   },
   "dark": {
    "w": 1440,
    "h": 1436,
    "kb": 65
   }
  },
  {
   "id": "dev-loading",
   "view": "developer-tools",
   "state": "loading",
   "title": "Checking tools",
   "how": "Discovery still running.",
   "note": "",
   "actions": [
    "click Developer Tools"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 16
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 16
   }
  },
  {
   "id": "dev-inspect-real",
   "view": "developer-tools",
   "state": "typical",
   "title": "After Inspect, unpatched",
   "how": "Inspect Bun cache pressed and both calls returned, on the real page.",
   "note": "Identical to Detected tools: the inspection result is never painted. ProviderCard emits inspected, App.vue immediately re-runs discovery, and the v-else-if discoveryLoading branch unmounts every card; the remounted card has no inspection. The size appears only on Home.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1436,
    "kb": 65
   },
   "dark": {
    "w": 1440,
    "h": 1436,
    "kb": 65
   }
  },
  {
   "id": "dev-inspect-refresh",
   "view": "developer-tools",
   "state": "dev-refresh-hang",
   "title": "After Inspect, refresh in flight",
   "how": "Inspect Bun cache returned; the follow-up provider refresh is still running.",
   "note": "All provider cards are replaced by one line of text while discovery re-runs.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 26
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 27
   }
  },
  {
   "id": "dev-inspecting",
   "view": "developer-tools",
   "state": "dev-inspecting",
   "title": "Inspecting Bun",
   "how": "Inspect Bun cache pressed; the call has not returned.",
   "note": "The busy label reads Inspecting. with a full stop instead of an ellipsis.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 41
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 40
   }
  },
  {
   "id": "dev-inspected",
   "view": "developer-tools",
   "state": "typical",
   "title": "Bun inspected",
   "how": "Inspect Bun cache returned a measured size and a Safe plan. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1662,
    "kb": 79
   },
   "dark": {
    "w": 1440,
    "h": 1662,
    "kb": 78
   }
  },
  {
   "id": "dev-review",
   "view": "developer-tools",
   "state": "typical",
   "title": "Bun cleanup confirmation",
   "how": "Review Bun cleanup pressed after inspection. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "The confirmation repeats the consequence text already shown in Reviewable plan; Confirm and clear uses the same accent as every Inspect button.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Review Bun cleanup"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1770,
    "kb": 85
   },
   "dark": {
    "w": 1440,
    "h": 1770,
    "kb": 88
   }
  },
  {
   "id": "dev-cleaning",
   "view": "developer-tools",
   "state": "dev-cleaning",
   "title": "Bun cleanup running",
   "how": "Confirm and clear pressed; the cleanup call has not returned. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Review Bun cleanup",
    "click Confirm and clear"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 44
   }
  },
  {
   "id": "dev-cleaned",
   "view": "developer-tools",
   "state": "typical",
   "title": "Bun cleanup verified",
   "how": "Cleanup returned and the cache was inspected again. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Review Bun cleanup",
    "click Confirm and clear"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 42
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 41
   }
  },
  {
   "id": "dev-cleanup-failed",
   "view": "developer-tools",
   "state": "dev-cleanup-failed",
   "title": "Bun cleanup failed",
   "how": "The backend rejected cleanup because the cache path changed after review. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache",
    "click Review Bun cleanup",
    "click Confirm and clear"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 45
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 48
   }
  },
  {
   "id": "dev-inspect-failed",
   "view": "developer-tools",
   "state": "dev-inspect-failed",
   "title": "npm inspection failed",
   "how": "Measuring the npm cache failed with Access is denied.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect npm cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 42
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 43
   }
  },
  {
   "id": "dev-uv-no-estimate",
   "view": "developer-tools",
   "state": "typical",
   "title": "uv inspected, no estimate",
   "how": "uv reports a cache size but no reclaim estimate. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect uv cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 45
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 43
   }
  },
  {
   "id": "dev-unsupported",
   "view": "developer-tools",
   "state": "dev-unsupported",
   "title": "npm version unsupported",
   "how": "Inspection of an unsupported npm major returns no item and no plan. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect npm cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 42
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 41
   }
  },
  {
   "id": "dev-unavailable-open",
   "view": "developer-tools",
   "state": "typical",
   "title": "Unavailable tools expanded",
   "how": "The Unavailable on this machine disclosure opened.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "open Unavailable on this machine"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1767,
    "kb": 79
   },
   "dark": {
    "w": 1440,
    "h": 1767,
    "kb": 80
   }
  },
  {
   "id": "dev-empty",
   "view": "developer-tools",
   "state": "dev-empty",
   "title": "No tool ready",
   "how": "No provider is available on this host.",
   "note": "",
   "actions": [
    "click Developer Tools"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 30
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 30
   }
  },
  {
   "id": "dev-filter-empty",
   "view": "developer-tools",
   "state": "typical",
   "title": "Filter matches nothing",
   "how": "A filter text that matches no provider.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "type Filter current lists"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 30
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 31
   }
  },
  {
   "id": "dev-inspected-1008",
   "view": "developer-tools",
   "state": "typical",
   "title": "Bun inspected, 1008 x 700",
   "how": "Bun inspected in a compact window. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 21
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 21
   }
  },
  {
   "id": "dev-inspected-720",
   "view": "developer-tools",
   "state": "typical",
   "title": "Bun inspected, 720 x 600",
   "how": "Bun inspected in a narrow window. Harness-patched: the card is kept mounted during the provider refresh, because the unpatched page never paints this result.",
   "note": "At 720 px the three result tiles stack, so one inspected card fills the window.",
   "actions": [
    "click Developer Tools",
    "click Inspect Bun cache"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    720,
    600
   ],
   "light": {
    "w": 720,
    "h": 600,
    "kb": 18
   },
   "dark": {
    "w": 720,
    "h": 600,
    "kb": 17
   }
  },
  {
   "id": "containers-typical",
   "view": "containers",
   "state": "typical",
   "title": "Docker and WSL available",
   "how": "Daemon reachable, complete ownership snapshot, three WSL distributions.",
   "note": "In light theme the item counts and sizes in the resource tiles and the WSL distribution names are rgb(244,247,251) on white; ownership groups, metric tiles and VHDX paths stay dark blocks.",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 3308,
    "kb": 143
   },
   "dark": {
    "w": 1440,
    "h": 3308,
    "kb": 165
   }
  },
  {
   "id": "containers-loading",
   "view": "containers",
   "state": "docker-loading",
   "title": "Inspecting Docker",
   "how": "Docker awareness still running at launch.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 35
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 35
   }
  },
  {
   "id": "containers-docker-unreachable",
   "view": "containers",
   "state": "docker-unreachable",
   "title": "Docker daemon not running",
   "how": "Docker CLI found but Docker Desktop is stopped.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1517,
    "kb": 77
   },
   "dark": {
    "w": 1440,
    "h": 1517,
    "kb": 85
   }
  },
  {
   "id": "containers-first-run",
   "view": "containers",
   "state": "first-run",
   "title": "Docker and WSL not installed",
   "how": "Neither the Docker CLI nor WSL is present.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 47
   }
  },
  {
   "id": "containers-incomplete",
   "view": "containers",
   "state": "docker-incomplete",
   "title": "Ownership snapshot incomplete",
   "how": "Some inspect calls failed; warnings are listed.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 3082,
    "kb": 141
   },
   "dark": {
    "w": 1440,
    "h": 3082,
    "kb": 167
   }
  },
  {
   "id": "containers-network-review",
   "view": "containers",
   "state": "typical",
   "title": "Network removal review",
   "how": "Review exact removal pressed on the unattached shop-api_default network.",
   "note": "",
   "actions": [
    "click Containers & WSL",
    "click Review exact removal"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 3673,
    "kb": 158
   },
   "dark": {
    "w": 1440,
    "h": 3673,
    "kb": 184
   }
  },
  {
   "id": "containers-network-removed",
   "view": "containers",
   "state": "typical",
   "title": "Network removal verified",
   "how": "Removal confirmed and verified absent.",
   "note": "",
   "actions": [
    "click Containers & WSL",
    "click Review exact removal",
    "click Confirm exact network removal"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 45
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 47
   }
  },
  {
   "id": "containers-network-failed",
   "view": "containers",
   "state": "network-failed",
   "title": "Network removal failed",
   "how": "The removal command returned an error from the daemon.",
   "note": "",
   "actions": [
    "click Containers & WSL",
    "click Review exact removal",
    "click Confirm exact network removal"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 46
   }
  },
  {
   "id": "containers-wsl-empty",
   "view": "containers",
   "state": "wsl-empty",
   "title": "WSL without distributions",
   "how": "WSL installed with no registered distribution; Docker stopped.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 51
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 54
   }
  },
  {
   "id": "containers-typical-1008",
   "view": "containers",
   "state": "typical",
   "title": "Docker and WSL, 1008 x 700",
   "how": "Containers page in a compact window.",
   "note": "",
   "actions": [
    "click Containers & WSL"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 22
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 24
   }
  },
  {
   "id": "projects-no-root",
   "view": "projects",
   "state": "first-run",
   "title": "No workspace root",
   "how": "No approved workspace root yet.",
   "note": "",
   "actions": [
    "click Projects"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 27
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 29
   }
  },
  {
   "id": "projects-not-refreshed",
   "view": "projects",
   "state": "typical",
   "title": "Root set, nothing listed",
   "how": "A root is approved, but the page was opened without pressing Refresh projects.",
   "note": "With an approved root the page shows only its heading until Refresh projects is pressed: discovery is not run on mount or on navigation.",
   "actions": [
    "click Projects"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 21
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 22
   }
  },
  {
   "id": "projects-loading",
   "view": "projects",
   "state": "projects-loading",
   "title": "Discovering projects",
   "how": "Refresh projects pressed; discovery has not returned.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 24
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 25
   }
  },
  {
   "id": "projects-list",
   "view": "projects",
   "state": "typical",
   "title": "Project list",
   "how": "Six marker-backed projects below the root.",
   "note": "In light theme every project name (h3) is rgb(244,247,251) on white and cannot be read.",
   "actions": [
    "click Projects",
    "click Refresh projects"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1455,
    "kb": 67
   },
   "dark": {
    "w": 1440,
    "h": 1455,
    "kb": 73
   }
  },
  {
   "id": "projects-empty",
   "view": "projects",
   "state": "projects-empty",
   "title": "No projects found",
   "how": "Complete discovery with no project.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 37
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 40
   }
  },
  {
   "id": "projects-incomplete",
   "view": "projects",
   "state": "projects-incomplete",
   "title": "Incomplete snapshot",
   "how": "Discovery hit a depth bound and an unreadable folder; skipped list opened.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "open Recorded and not traversed"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1480,
    "kb": 71
   },
   "dark": {
    "w": 1440,
    "h": 1480,
    "kb": 81
   }
  },
  {
   "id": "projects-error",
   "view": "projects",
   "state": "projects-error",
   "title": "Discovery rejected",
   "how": "The backend refused discovery because no root is approved on its side.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 23
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 26
   }
  },
  {
   "id": "projects-detail",
   "view": "projects",
   "state": "typical",
   "title": "Project detail",
   "how": "View details on shop-web.",
   "note": "The page ends with No project cleanup path and a boundary saying deletion is unavailable, while every artifact row offers Review removal. Size reads Unavailable until Measure is pressed, and the result appears far below the button.",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 2595,
    "kb": 115
   },
   "dark": {
    "w": 1440,
    "h": 2595,
    "kb": 121
   }
  },
  {
   "id": "projects-measuring",
   "view": "projects",
   "state": "measure-running",
   "title": "Measuring",
   "how": "Measure logical bytes pressed; the call has not returned.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 43
   }
  },
  {
   "id": "projects-measured",
   "view": "projects",
   "state": "typical",
   "title": "Measured, full count",
   "how": "Measurement returned a complete count.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 3274,
    "kb": 145
   },
   "dark": {
    "w": 1440,
    "h": 3274,
    "kb": 157
   }
  },
  {
   "id": "projects-measured-partial",
   "view": "projects",
   "state": "measure-partial",
   "title": "Measured, partial",
   "how": "Two paths were skipped for safety (a reparse point and a locked file).",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "scroll to the result"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 49
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 48
   }
  },
  {
   "id": "projects-measured-excluded",
   "view": "projects",
   "state": "measure-excluded",
   "title": "Measured with exclusions",
   "how": "Two exclusion rules sent; one matched.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "scroll to the result"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 44
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 42
   }
  },
  {
   "id": "projects-measured-cancelled",
   "view": "projects",
   "state": "measure-cancelled",
   "title": "Measurement cancelled",
   "how": "The measurement returned a cancelled partial count.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "scroll to the result"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 44
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 47
   }
  },
  {
   "id": "projects-measure-failed",
   "view": "projects",
   "state": "measure-failed",
   "title": "Measurement failed",
   "how": "The backend could not confirm the project because discovery was incomplete.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Measure logical bytes",
    "scroll to the error"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 42
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 45
   }
  },
  {
   "id": "projects-removal-review",
   "view": "projects",
   "state": "typical",
   "title": "Removal review",
   "how": "Review removal pressed on node_modules.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Review removal",
    "scroll to the review"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 39
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 40
   }
  },
  {
   "id": "projects-removal-done",
   "view": "projects",
   "state": "typical",
   "title": "Removal verified",
   "how": "Removal confirmed; the artifact is verified absent.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Review removal",
    "click Confirm exact removal",
    "scroll to the outcome"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 38
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 38
   }
  },
  {
   "id": "projects-removal-failed",
   "view": "projects",
   "state": "removal-failed",
   "title": "Removal failed, file in use",
   "how": "Filesystem removal returned an error for a locked file.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details",
    "click Review removal",
    "click Confirm exact removal",
    "scroll to the outcome"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 42
   }
  },
  {
   "id": "projects-detail-1008",
   "view": "projects",
   "state": "typical",
   "title": "Project detail, 1008 x 700",
   "how": "Project detail in a compact window.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 15
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 16
   }
  },
  {
   "id": "projects-detail-720",
   "view": "projects",
   "state": "typical",
   "title": "Project detail, 720 x 600",
   "how": "Project detail in a narrow window.",
   "note": "",
   "actions": [
    "click Projects",
    "click Refresh projects",
    "click View details"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    720,
    600
   ],
   "light": {
    "w": 720,
    "h": 600,
    "kb": 13
   },
   "dark": {
    "w": 720,
    "h": 600,
    "kb": 14
   }
  },
  {
   "id": "history-filled",
   "view": "history",
   "state": "typical",
   "title": "History with records",
   "how": "Six recorded outcomes.",
   "note": "Provider column shows raw ids (project.artifact-removal, docker.network) and the Measurement column raw kinds (measured-logical); dates use the locale default with seconds.",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 36
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 37
   }
  },
  {
   "id": "history-empty",
   "view": "history",
   "state": "history-empty",
   "title": "No history",
   "how": "No cleanup recorded yet.",
   "note": "",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 20
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 20
   }
  },
  {
   "id": "history-loading",
   "view": "history",
   "state": "history-loading",
   "title": "Reading history",
   "how": "The history call has not returned.",
   "note": "",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 16
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 16
   }
  },
  {
   "id": "history-error",
   "view": "history",
   "state": "history-error",
   "title": "History failed",
   "how": "SQLite was busy.",
   "note": "",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 17
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 20
   }
  },
  {
   "id": "history-filled-1008",
   "view": "history",
   "state": "typical",
   "title": "History, 1008 x 700",
   "how": "History in a compact window.",
   "note": "",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 26
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 26
   }
  },
  {
   "id": "history-filled-720",
   "view": "history",
   "state": "typical",
   "title": "History, 720 x 600",
   "how": "History in a narrow window.",
   "note": "",
   "actions": [
    "click History"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    720,
    600
   ],
   "light": {
    "w": 720,
    "h": 600,
    "kb": 20
   },
   "dark": {
    "w": 720,
    "h": 600,
    "kb": 20
   }
  },
  {
   "id": "settings-typical",
   "view": "settings",
   "state": "typical",
   "title": "Settings",
   "how": "Saved settings with a workspace root and one exclusion.",
   "note": "Settings is one long panel with its own Save button; nothing marks unsaved changes, and the theme applies only after Save.",
   "actions": [
    "click Settings"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1144,
    "kb": 47
   },
   "dark": {
    "w": 1440,
    "h": 1144,
    "kb": 46
   }
  },
  {
   "id": "settings-no-root",
   "view": "settings",
   "state": "settings-no-root",
   "title": "Settings, first run",
   "how": "No workspace root approved.",
   "note": "",
   "actions": [
    "click Settings"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 42
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 41
   }
  },
  {
   "id": "settings-saving",
   "view": "settings",
   "state": "settings-saving",
   "title": "Saving",
   "how": "Save settings pressed; the call has not returned.",
   "note": "",
   "actions": [
    "click Settings",
    "click Save settings"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 43
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 43
   }
  },
  {
   "id": "settings-saved",
   "view": "settings",
   "state": "typical",
   "title": "Saved",
   "how": "Save settings returned.",
   "note": "",
   "actions": [
    "click Settings",
    "click Save settings"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1181,
    "kb": 48
   },
   "dark": {
    "w": 1440,
    "h": 1181,
    "kb": 47
   }
  },
  {
   "id": "settings-save-error",
   "view": "settings",
   "state": "settings-save-error",
   "title": "Save rejected",
   "how": "The backend rejected a workspace root that does not exist.",
   "note": "",
   "actions": [
    "click Settings",
    "type D:\\work\\missing as the workspace root",
    "click Save settings"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1185,
    "kb": 51
   },
   "dark": {
    "w": 1440,
    "h": 1185,
    "kb": 52
   }
  },
  {
   "id": "settings-advanced",
   "view": "settings",
   "state": "typical",
   "title": "Advanced diagnostics open",
   "how": "The Advanced diagnostics disclosure opened.",
   "note": "",
   "actions": [
    "click Settings",
    "open Advanced diagnostics"
   ],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1991,
    "kb": 79
   },
   "dark": {
    "w": 1440,
    "h": 1991,
    "kb": 81
   }
  },
  {
   "id": "settings-1008",
   "view": "settings",
   "state": "typical",
   "title": "Settings, 1008 x 700",
   "how": "Settings in a compact window.",
   "note": "",
   "actions": [
    "click Settings"
   ],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 27
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 27
   }
  },
  {
   "id": "m7-select",
   "view": "m7",
   "state": "select",
   "title": "M7: choose caches",
   "how": "Proposed multi-select list with risk, recovery cost, in-use rows and a running total.",
   "note": "Design mock with fake data, rendered from docs/ui-review/proposal/m7-developer-caches.html.",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 44
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 44
   }
  },
  {
   "id": "m7-select-full",
   "view": "m7",
   "state": "select",
   "title": "M7: choose caches, whole list",
   "how": "The full proposed list, grown until nothing scrolls.",
   "note": "",
   "actions": [],
   "crop": "full",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 1341,
    "kb": 60
   },
   "dark": {
    "w": 1440,
    "h": 1341,
    "kb": 61
   }
  },
  {
   "id": "m7-confirm",
   "view": "m7",
   "state": "confirm",
   "title": "M7: confirm",
   "how": "Proposed confirmation dialog listing exactly what will be cleaned.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 47
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 47
   }
  },
  {
   "id": "m7-results",
   "view": "m7",
   "state": "results",
   "title": "M7: results",
   "how": "Proposed results: bytes freed per cache and in total, plus skipped and failed caches.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "light": {
    "w": 1440,
    "h": 900,
    "kb": 37
   },
   "dark": {
    "w": 1440,
    "h": 900,
    "kb": 37
   }
  },
  {
   "id": "m7-select-1008",
   "view": "m7",
   "state": "select",
   "title": "M7: choose caches, 1008 x 700",
   "how": "Proposed list in a compact window; the navigation pane collapses to icons.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 29
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 29
   }
  },
  {
   "id": "m7-results-1008",
   "view": "m7",
   "state": "results",
   "title": "M7: results, 1008 x 700",
   "how": "Proposed results in a compact window.",
   "note": "",
   "actions": [],
   "crop": "window",
   "themes": [
    "light",
    "dark"
   ],
   "size": [
    1008,
    700
   ],
   "light": {
    "w": 1008,
    "h": 700,
    "kb": 28
   },
   "dark": {
    "w": 1008,
    "h": 700,
    "kb": 28
   }
  }
 ],
 "skipped": [
  {
   "view": "developer-tools",
   "state": "Discovery error",
   "why": "DiscoverDeveloperProviders returns no error in Go; the error branch is reachable only if the Wails bridge itself fails."
  },
  {
   "view": "developer-tools",
   "state": "pnpm / not-applicable / workspace-required cards",
   "why": "The template renders no card or notice for not-applicable and workspace-required providers; pnpm needs-configuration is shown in dev-typical."
  },
  {
   "view": "containers",
   "state": "Docker or WSL error text",
   "why": "InspectDockerAwareness and InspectWSLAwareness return no error in Go; failures arrive as daemon or WSL messages, shown in the unreachable and not-installed states."
  },
  {
   "view": "containers",
   "state": "Network removal busy",
   "why": "Same layout as the review with the button reading Removing and verifying; covered by the Bun cleanup running state."
  },
  {
   "view": "projects",
   "state": "Cancelling",
   "why": "Needs a cancel request while a measurement is in flight; the resulting partial count is shown as Measurement cancelled."
  },
  {
   "view": "projects",
   "state": "Removal busy",
   "why": "Same layout as Removal review with the confirm button reading Removing and verifying."
  },
  {
   "view": "settings",
   "state": "Settings load error",
   "why": "Settings() returns no error in Go."
  },
  {
   "view": "settings",
   "state": "Elevation probe states",
   "why": "Advanced diagnostics only; the UAC probe needs a real elevated helper."
  }
 ],
 "real": []
};
