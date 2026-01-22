
const connectWalletButton = document.getElementById('connectWalletButton');

connectWalletButton.addEventListener('click', connectWallet);


async function connectWallet() {
    console.log("Connect Wallet button clicked");
    // Add wallet connection logic here

    const addresses = await window.ethereum.request({ method: 'eth_requestAccounts' });
    const address = addresses[0];

    console.log("Connected address:", address);

    const message = "Verify login nonce: 12345";

    const signature = await window.ethereum.request({
        method: 'personal_sign',
        params: [message, address],
    });

    console.log("Signature:", signature);
}