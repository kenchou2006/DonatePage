console.log("Sanity check!");

let stripe = null;

// Helper to set an optional error message element with id `stripe-error` if present
function setStripeErrorMessage(message) {
  const el = document.getElementById('stripe-error');
  if (el) {
    el.textContent = message;
    // Only show the error container when there's a message
    if (message) {
      el.style.display = 'block';
    } else {
      el.style.display = 'none';
    }
  }
}

// Get Stripe publishable key
fetch("/config/")
.then((result) => {
  if (!result.ok) throw new Error('Failed to fetch /config/ (status ' + result.status + ')');
  return result.json();
})
.then((data) => {
  if (!data || !data.publicKey) throw new Error('No publicKey returned from /config/');

  // Security guard: do not initialize Stripe with live keys on insecure origins
  if (location.protocol !== 'https:' && data.publicKey.startsWith('pk_live_')) {
    console.error('Detected live Stripe publishable key on an insecure origin. Stripe initialization aborted.');
    setStripeErrorMessage('Payment disabled: live Stripe keys cannot be used over HTTP. Use test keys locally or serve the site over HTTPS.');
    const btn = document.querySelector('#submitBtn');
    if (btn) btn.disabled = true;
    return;
  }

  // Initialize Stripe.js
  try {
    stripe = Stripe(data.publicKey);
  } catch (e) {
    console.error('Stripe initialization failed:', e);
    setStripeErrorMessage('Stripe initialization failed. Check console for details.');
    return;
  }

  // Event handler
  const submitBtn = document.querySelector("#submitBtn");
  if (!submitBtn) {
    console.warn('#submitBtn not found in DOM');
    return;
  }

  submitBtn.addEventListener("click", () => {
    if (!stripe) {
      alert('Payment is not available. Stripe is not initialized.');
      return;
    }

    // Read amount from input and validate
    const amountInput = document.getElementById('amountInput');
    let amountValue = 0;
    if (amountInput) {
      amountValue = parseInt(amountInput.value, 10);
    }
    if (!amountValue || amountValue <= 0) {
      alert('Please enter a valid donation amount (number greater than 0).');
      return;
    }

    // Read currency selection if available
    const currencySelect = document.getElementById('currencySelect');
    const currency = currencySelect ? String(currencySelect.value || 'twd').toLowerCase() : 'twd';

    submitBtn.disabled = true;
    // Get Checkout Session ID by POSTing amount and currency as JSON
    fetch("/create-checkout-session/", {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ amount: amountValue, currency })
    })
    .then((result) => {
      // Always try to parse JSON body so we can show server-provided error messages
      return result.json().then((json) => {
        if (!result.ok) {
          const serverMsg = (json && (json.error || json.message)) ? (json.error || json.message) : ('Failed to create checkout session (status ' + result.status + ')');
          throw new Error(serverMsg);
        }
        return json;
      }).catch((parseErr) => {
        // If parsing fails and response wasn't ok, throw a generic status error
        if (!result.ok) throw new Error('Failed to fetch /create-checkout-session/ (status ' + result.status + ')');
        // If parsing failed but response was ok, propagate parse error
        throw parseErr;
      });
    })
    .then((data) => {
      if (!data) throw new Error('No data returned from create-checkout-session');
      if (data.error) throw new Error(data.error);
      if (!data.sessionId) throw new Error('No sessionId in create-checkout-session response');

      // Redirect to Stripe Checkout
      return stripe.redirectToCheckout({sessionId: data.sessionId});
    })
    .then((res) => {
      if (res && res.error) {
        // redirectToCheckout only returns a value if there was an error
        console.error('redirectToCheckout error:', res.error);
        alert('Stripe Checkout redirect failed: ' + (res.error && res.error.message ? res.error.message : 'Unknown error'));
      }
    })
    .catch((err) => {
      console.error(err);
      alert('Payment initiation failed: ' + err.message);
    })
    .finally(() => {
      submitBtn.disabled = false;
    });
  });
})
.catch((err) => {
  console.error('Failed to load Stripe configuration:', err);
  setStripeErrorMessage('Could not load payment configuration. See console for details.');
  const btn = document.querySelector('#submitBtn');
  if (btn) btn.disabled = true;
});