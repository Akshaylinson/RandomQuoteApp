document.addEventListener('DOMContentLoaded', () => {
    const quoteEl = document.getElementById('quote');
    const authorEl = document.getElementById('author');
    const newQuoteBtn = document.getElementById('newQuote');
    const copyBtn = document.getElementById('copyQuote');
    const tweetBtn = document.getElementById('tweetQuote');

    async function fetchQuote() {
        try {
            quoteEl.textContent = 'Loading...';
            authorEl.textContent = '';
            
            const response = await fetch('/api/quote');
            const data = await response.json();
            quoteEl.textContent = data.text;
            authorEl.textContent = data.author ? `— ${data.author}` : '';
        } catch (error) {
            console.error('Error:', error);
            quoteEl.textContent = 'Failed to load quote';
        }
    }

    function copyQuote() {
        const text = `${quoteEl.textContent} ${authorEl.textContent}`;
        navigator.clipboard.writeText(text);
    }

    function tweetQuote() {
        const text = encodeURIComponent(`${quoteEl.textContent} ${authorEl.textContent}`);
        window.open(`https://twitter.com/intent/tweet?text=${text}`, '_blank');
    }

    newQuoteBtn.addEventListener('click', fetchQuote);
    copyBtn.addEventListener('click', copyQuote);
    tweetBtn.addEventListener('click', tweetQuote);

    fetchQuote();
});