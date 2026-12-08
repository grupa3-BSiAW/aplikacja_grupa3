document.querySelectorAll("form.potwierdz").forEach(function (form) {
    form.addEventListener("submit", function (e) {
        if (!confirm(form.dataset.pytanie)) {
            e.preventDefault();
        }
    });
});
