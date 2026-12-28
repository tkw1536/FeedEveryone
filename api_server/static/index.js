"use strict";

(function () {
    for (let n = 1; n <= 6; n++) {
        document.querySelectorAll('h' + n).forEach((hN) => {
            // get the id of the heading
            const id = hN.getAttribute('id');
            if (!id) return;

            // create a link for it
            const a = document.createElement('a');
            a.className = 'autolink';
            a.href = '#' + id;
            a.innerHTML = '#';

            // and add the link to it
            hN.appendChild(a);
        });
    };
})();

(function () {
    const element = document.getElementById('add-share-button');
    if (!element) return;

    const isGerman = document.documentElement.lang === 'de';
    const media = window.matchMedia('(prefers-color-scheme: dark)');

    const currentTheme = () => {
        const stored = document.documentElement.dataset.theme;
        if (stored === 'light' || stored === 'dark') return stored;
        return media.matches ? 'dark' : 'light';
    };

    const a = document.createElement('a');
    a.setAttribute('href', 'javascript:void(0)');
    const icon = document.createElement('span');
    icon.setAttribute('aria-hidden', 'true');
    a.append(icon);

    const updateLabel = () => {
        const dark = currentTheme() === 'dark';
        const label = isGerman
            ? (dark ? 'Heller Modus' : 'Dunkler Modus')
            : (dark ? 'Light Mode' : 'Dark Mode');
        icon.textContent = dark ? '☀️' : '🌙';
        a.setAttribute('aria-label', label);
        a.setAttribute('title', label);
    };

    a.addEventListener('click', (evt) => {
        evt.preventDefault();
        const next = currentTheme() === 'dark' ? 'light' : 'dark';
        document.documentElement.dataset.theme = next;
        try {
            localStorage.setItem('theme', next);
        } catch (e) {}
        updateLabel();
    });

    updateLabel();
    media.addEventListener('change', updateLabel);

    element.append(document.createTextNode(' '));
    element.append(a);
})();

(function () {
    // ensure the share api is there
    if (typeof navigator.share !== 'function') {
        console.warn('navigator.share is not a function');
        return;
    };

    // find the element to add the share button to
    const element = document.getElementById('add-share-button');
    if (!element) {
        console.warn('no share to add');
        return;
    };

    // create element
    const a = document.createElement('a');
    const shareLabel = document.documentElement.lang !== 'de' ? 'Share' : 'Teilen';
    a.setAttribute('href', 'javascript:void(0)');
    a.setAttribute('aria-label', shareLabel);
    a.setAttribute('title', shareLabel);
    const shareIcon = document.createElement('span');
    shareIcon.setAttribute('aria-hidden', 'true');
    shareIcon.textContent = '🔗';
    a.append(shareIcon);

    // add the link (after language and theme controls)
    element.append(document.createTextNode(' '));
    element.append(a);

    a.addEventListener('click', (evt) => {
        evt.preventDefault();

        const description = document.querySelector('meta[name=description]');
        const metaDescription = (description && description.hasAttribute('content')) ? description.getAttribute('content') : undefined;

        navigator.share({
            'text': metaDescription,
            'title': document.title,
            'url': location.href,
        });
    });
})();

(function () {
    // find the autosort list and place to put the ui
    // and make sure they exist
    const autoSortList = document.querySelector('ul#autosort-list');
    const autoSortUI = document.querySelector('#autosort-ui');
    if (!autoSortUI || !autoSortList) return;

    const increasingText = autoSortUI.getAttribute('data-increasing-text');
    const decreasingText = autoSortUI.getAttribute('data-decreasing-text');

    // known sorting criteria
    const criteriaCategories = new Map();

    // determine all the actual sections
    const items = Array.from(autoSortList.querySelectorAll('li a'))
        .map((a) => {
            const li = a.parentElement;
            if (!li) return null;
            if (li.tagName !== 'LI') return null;

            // get the href element
            const href = a.getAttribute('href');
            if (!href) return null;

            // get the section being linked
            if (!href.startsWith('#')) return null;
            const section = document.getElementById(href.substring(1));
            if (!section) return null;
            if (section.tagName !== 'ARTICLE') return null;

            // parse all the data values
            const values = Array.from(section.querySelectorAll('tr'))
                .map(function (tr) {
                    // get the closest summary element
                    const details = tr.closest('details');
                    if (!details) return null;
                    const summary = details.querySelector('summary');
                    if (!summary) return null;
                    const category = summary.textContent;


                    // find rows with a header label and a value cell
                    const th = tr.querySelector('th');
                    const td = tr.querySelector('td');
                    if (!th || !td) return null;

                    // find all the attributes of this thing
                    const value = td.querySelector('math mn');
                    if (!value) return null;
                    const sort = parseFloat(value.textContent.replaceAll(',', '.'));

                    const attr = th.textContent.trim();

                    // add it to the appropriate critera set
                    if (!criteriaCategories.has(category)) {
                        criteriaCategories.set(category, new Set());
                    };

                    criteriaCategories.get(category).add(attr);

                    // return a key-value pair
                    return [
                        attr,
                        {
                            sort: sort,
                            value: td.querySelector('math'),
                        }
                    ];
                })
                .filter(function (e) { return e !== null });

            return { li: li, values: new Map(values) };
        }).filter(function (e) { return e !== null });

    const doSort = (criterion, increasing) => {
        // create a copy of the items
        const sortedItems = items.slice(0).map((item, index) => {
            const value = (criterion === null) ? { sort: index } : (item.values.get(criterion) ?? {});
            return {
                li: item.li,
                sort: value.sort ?? 0,
                value: value.value ?? null,
            };
        });

        // remove all the items from the list
        sortedItems.forEach(li => autoSortList.removeChild(li.li));

        // sort in the right order
        if (increasing) {
            sortedItems.sort((a, b) => a.sort - b.sort);
        } else {
            sortedItems.sort((a, b) => b.sort - a.sort);
        };

        // add the items back and update the value element
        sortedItems.forEach(elem => {
            // make sure there is a class for spacing
            elem.li.classList.add('sorted-list-item');

            const span = elem.li.querySelector('span.sort-value');
            if (span) {
                span.parentNode.removeChild(span);
            };

            // make a clone of the value element or create one for spacing
            let valueElem = elem.value;
            if (valueElem) {
                const value = document.createElement('span');
                elem.li.appendChild(value);
                value.setAttribute('class', 'sort-value');
                value.appendChild(document.createTextNode(' '));
                value.appendChild(valueElem.cloneNode(true));
            };

            // and append the child to it!
            autoSortList.appendChild(elem.li);
        });

        // update the ui for the sort critera
        Array.from(autoSortUI.querySelectorAll('a'))
            .forEach(a => {
                const aCriterion = a.getAttribute('data-sort-criterion') ?? '';

                a.innerHTML = '';
                a.appendChild(document.createTextNode(aCriterion));

                if (aCriterion !== criterion) {
                    // remove the class and sort stage
                    a.classList.remove('active');
                    a.removeAttribute('aria-current');
                    a.setAttribute('data-sort-stage', '0');
                    return;
                };

                a.classList.add('active');
                a.setAttribute('aria-current', 'true');
                a.appendChild(document.createTextNode(' '));

                const info = document.createElement('span');
                if (increasing) {
                    info.appendChild(document.createTextNode('+'));
                    info.setAttribute('aria-description', increasingText);
                } else {
                    info.appendChild(document.createTextNode('-'));
                    info.setAttribute('aria-description', decreasingText);
                };

                a.appendChild(info);
            });
    };

    autoSortUI.innerHTML = '';

    criteriaCategories.forEach((criteria, category) => {
        const group = document.createElement('div');
        group.className = 'sort-group';
        autoSortUI.appendChild(group);

        const label = document.createElement('span');
        label.className = 'sort-group-label';
        label.textContent = category.replace(/\s*\([^)]*\)\s*$/, '');
        group.appendChild(label);

        const options = document.createElement('div');
        options.className = 'sort-group-options';
        group.appendChild(options);

        criteria.forEach(criterion => {
            // create an element that sorts increasing by default
            const a = document.createElement('a');
            a.setAttribute('href', 'javascript:void(0)');
            a.setAttribute('data-sort-criterion', criterion);
            a.setAttribute('data-sort-stage', '0');

            // add the text node thing
            a.appendChild(document.createTextNode(criterion));
            a.addEventListener('click', (evt) => {
                evt.preventDefault(true);

                const stage = a.getAttribute('data-sort-stage');
                if (stage === '0') {
                    a.setAttribute('data-sort-stage', '1');
                    doSort(criterion, true);
                } else if (stage === '1') {
                    a.setAttribute('data-sort-stage', '2');
                    doSort(criterion, false);
                } else {
                    a.setAttribute('data-sort-stage', '0');
                    doSort(null, true);
                };
            });

            options.appendChild(a);
        });
    });


    doSort(null, true);
})();