function generateQR() {
    const input = document.getElementById('text') as HTMLInputElement | null;
    const text = input?.value ?? '';
    if (!text) {
        alert('Please enter some text');
        return;
    }

    const img = document.getElementById('qrcode') as HTMLImageElement | null;
    if (!img) {
        console.error('QR image element not found');
        return;
    }
    // Make the image source the path to the QR code service, passing the text
    img.src = `/qrservice?text=${encodeURIComponent(text)}`;
}

export function initializeQRGenerator() {
    const button = document.getElementById('generateButton');
    if (button) {
        button.addEventListener('click', generateQR);
    } else {
        console.error('Generate button not found');
    }
}
