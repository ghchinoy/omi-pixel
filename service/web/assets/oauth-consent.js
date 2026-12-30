const cfg = window.__OMI_OAUTH__ || {};
const authBox = document.getElementById('oauth-auth-box');
const errorBox = document.getElementById('oauth-error-box');
const signInBtn = document.getElementById('oauth-signin-btn');
const approveBtn = document.getElementById('oauth-approve-btn');
const denyBtn = document.getElementById('oauth-deny-btn');

let currentUser = null;
let busy = false;

function showError(msg) {
  if (!errorBox) return;
  errorBox.textContent = msg || 'Authorization failed.';
  errorBox.hidden = false;
}

function clearError() {
  if (!errorBox) return;
  errorBox.textContent = '';
  errorBox.hidden = true;
}

function setBusy(state) {
  busy = state;
  if (signInBtn) signInBtn.disabled = state;
  if (approveBtn) approveBtn.disabled = state;
  if (denyBtn) denyBtn.disabled = state;
}

function updateAuthUI() {
  if (cfg.authDisabled) {
    authBox.textContent = 'Local No-Auth Mode (AUTH_DISABLED=true): approving as dev-user@localhost.';
    signInBtn.hidden = true;
    approveBtn.hidden = false;
    return;
  }
  if (currentUser) {
    authBox.textContent = `Signed in as ${currentUser.email || currentUser.uid}.`;
    signInBtn.hidden = true;
    approveBtn.hidden = false;
  } else {
    authBox.textContent = 'Sign in with your allowlisted Google account to approve access.';
    signInBtn.hidden = false;
    approveBtn.hidden = true;
  }
}

async function submitDecision(decision) {
  if (busy) return;
  clearError();
  setBusy(true);
  try {
    let idToken = '';
    if (decision === 'approve' && !cfg.authDisabled) {
      if (!currentUser) {
        throw new Error('Please sign in with Google first.');
      }
      idToken = await currentUser.getIdToken(true);
    }

    const resp = await fetch('/oauth/authorize', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        decision,
        firebase_id_token: idToken,
        ...(cfg.request || {}),
      }),
    });

    const data = await resp.json().catch(() => ({}));
    if (!resp.ok) {
      throw new Error(data.error_description || data.error || `Request failed (${resp.status})`);
    }
    if (!data.redirect_url) {
      throw new Error('Missing redirect_url from authorization server.');
    }
    window.location.assign(data.redirect_url);
  } catch (err) {
    showError(err?.message || 'Unable to complete authorization.');
    setBusy(false);
  }
}

if (denyBtn) {
  denyBtn.addEventListener('click', () => submitDecision('deny'));
}
if (approveBtn) {
  approveBtn.addEventListener('click', () => submitDecision('approve'));
}

if (cfg.authDisabled) {
  updateAuthUI();
} else if (window.firebase && cfg.firebaseConfig && cfg.firebaseConfig.apiKey) {
  if (!window.firebase.apps.length) {
    window.firebase.initializeApp(cfg.firebaseConfig);
  }
  const auth = window.firebase.auth();
  auth.onAuthStateChanged((user) => {
    currentUser = user;
    updateAuthUI();
  });
  if (signInBtn) {
    signInBtn.addEventListener('click', async () => {
      clearError();
      setBusy(true);
      try {
        const provider = new window.firebase.auth.GoogleAuthProvider();
        await auth.signInWithPopup(provider);
      } catch (err) {
        showError(err?.message || 'Google sign-in failed.');
      } finally {
        setBusy(false);
      }
    });
  }
} else {
  authBox.textContent = 'Firebase Web configuration is not available on this server.';
  showError('Set FIREBASE_API_KEY and Firebase web config in infra/.env to enable interactive OAuth sign-in.');
}
