/**
 * Joinc AI - Pure JS BM25 Full-Text Search Engine Client
 * Zero-dependency, lightweight (~3KB) in-memory search client.
 */
(function () {
  'use strict';

  // BM25 하이퍼파라미터
  const K1 = 1.2;
  const B = 0.75;

  let searchIndex = null;
  let isFetching = false;
  let selectedIndex = -1;
  let currentLangFilter = 'auto'; // 'auto', 'ko', 'en', 'all'

  // CJK 유니코드 판별
  function isCJK(code) {
    return (
      (code >= 0xac00 && code <= 0xd7af) || // 한글 음절
      (code >= 0x1100 && code <= 0x11ff) || // 한글 자모
      (code >= 0x3130 && code <= 0x318f) || // 호환 자모
      (code >= 0x4e00 && code <= 0x9fff) || // CJK 한자
      (code >= 0x3040 && code <= 0x309f) || // 히라가나
      (code >= 0x30a0 && code <= 0x30ff)    // 가타카나
    );
  }

  // Go 엔진(tokenizer.go)과 동일한 CJK Bi-gram + 영문 단어 토크나이저
  function tokenize(text) {
    if (!text) return [];
    const lower = text.toLowerCase();
    const words = lower.split(/[\s\p{P}\p{S}]+/u).filter(Boolean);
    const tokens = [];

    for (const word of words) {
      const runes = Array.from(word);
      let cjk = [];
      let nonCjk = [];

      const flushNonCjk = () => {
        if (nonCjk.length >= 2) {
          tokens.push(nonCjk.join(''));
        }
        nonCjk = [];
      };

      const flushCJK = () => {
        if (cjk.length === 1) {
          tokens.push(cjk[0]);
        } else if (cjk.length > 1) {
          for (let i = 0; i < cjk.length - 1; i++) {
            tokens.push(cjk[i] + cjk[i + 1]);
          }
        }
        cjk = [];
      };

      for (const ch of runes) {
        const code = ch.codePointAt(0);
        if (isCJK(code)) {
          flushNonCjk();
          cjk.push(ch);
        } else if (/^[a-z0-9]$/i.test(ch)) {
          flushCJK();
          nonCjk.push(ch);
        } else {
          flushNonCjk();
          flushCJK();
        }
      }
      flushNonCjk();
      flushCJK();
    }
    return tokens;
  }

  // 인덱스 지연 로드 (On-Demand Fetch)
  async function loadIndex() {
    if (searchIndex) return searchIndex;
    if (isFetching) return null;

    isFetching = true;
    try {
      const res = await fetch('/search/search-index.json');
      if (!res.ok) throw new Error(`HTTP error! status: ${res.status}`);
      searchIndex = await res.json();
      return searchIndex;
    } catch (err) {
      console.error('[Search] Failed to load search-index.json:', err);
      return null;
    } finally {
      isFetching = false;
    }
  }

  // 현재 브라우저 페이지의 언어 환경 감지
  function detectCurrentLang() {
    if (window.location.pathname.startsWith('/en/')) {
      return 'en';
    }
    const htmlLang = document.documentElement.lang || 'ko';
    return htmlLang.toLowerCase().startsWith('en') ? 'en' : 'ko';
  }

  // BM25 점수 산출 및 랭킹
  function search(query, targetLang) {
    if (!searchIndex || !query.trim()) return [];

    const queryTokens = tokenize(query);
    if (queryTokens.length === 0) return [];

    const totalDocs = searchIndex.total_docs || searchIndex.documents.length;
    const avgdl = searchIndex.avg_doc_length || 300;
    const docMap = new Map();
    searchIndex.documents.forEach((doc) => docMap.set(doc.id, doc));

    // 매칭된 문서별 점수 누적
    const scores = new Map(); // docId -> score

    for (const token of queryTokens) {
      const docIds = searchIndex.index[token];
      if (!docIds || docIds.length === 0) continue;

      const df = docIds.length;
      // IDF = ln((N - df + 0.5) / (df + 0.5) + 1)
      const idf = Math.log((totalDocs - df + 0.5) / (df + 0.5) + 1);

      for (const id of docIds) {
        const doc = docMap.get(id);
        if (!doc) continue;

        // 언어 필터링
        if (targetLang && targetLang !== 'all' && doc.lang !== targetLang) {
          continue;
        }

        // 바이너리 TF(출현 여부) 기반 점수 + 문서 길이 정규화
        const docLen = doc.length || avgdl;
        const norm = 1 - B + B * (docLen / avgdl);
        const tf = 1; // 단어 매칭 기본 빈도
        let termScore = idf * ((tf * (K1 + 1)) / (tf + K1 * norm));

        // 제목 매칭 가중치 부스트 (Title Boost 2.5x)
        if (doc.title && doc.title.toLowerCase().includes(token)) {
          termScore *= 2.5;
        }
        // 카테고리 매칭 가중치 부스트 (1.5x)
        if (doc.category && doc.category.toLowerCase().includes(token)) {
          termScore *= 1.5;
        }

        scores.set(id, (scores.get(id) || 0) + termScore);
      }
    }

    // 점수 내림차순 정렬
    const results = Array.from(scores.entries())
      .map(([id, score]) => ({ document: docMap.get(id), score }))
      .sort((a, b) => b.score - a.score)
      .slice(0, 15); // 상위 15건

    return results;
  }

  // 텍스트 내 검색 키워드 하이라이팅
  function highlight(text, queryTokens) {
    if (!text) return '';
    if (!queryTokens || queryTokens.length === 0) return escapeHTML(text);

    let escaped = escapeHTML(text);
    for (const token of queryTokens) {
      if (token.length < 2) continue;
      const re = new RegExp(`(${escapeRegex(token)})`, 'gi');
      escaped = escaped.replace(re, '<mark class="bg-blue-100 text-blue-900 font-semibold px-0.5 rounded">$1</mark>');
    }
    return escaped;
  }

  function escapeHTML(str) {
    return str
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#039;');
  }

  function escapeRegex(str) {
    return str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  }

  // UI 모달 컨트롤러
  function initSearchModal() {
    const modal = document.getElementById('search-modal');
    const input = document.getElementById('search-input');
    const resultsContainer = document.getElementById('search-results');
    const countBadge = document.getElementById('search-count');
    const openBtns = document.querySelectorAll('[data-search-trigger]');
    const closeBtn = document.getElementById('search-close-btn');
    const tabBtns = document.querySelectorAll('[data-search-tab]');

    if (!modal || !input || !resultsContainer) return;

    let activeLang = detectCurrentLang();

    function openModal() {
      modal.classList.remove('hidden');
      document.body.classList.add('overflow-hidden');
      loadIndex().then(() => {
        input.focus();
        if (input.value) performSearch();
      });
      updateActiveTabUI();
    }

    function closeModal() {
      modal.classList.add('hidden');
      document.body.classList.remove('overflow-hidden');
      selectedIndex = -1;
    }

    function updateActiveTabUI() {
      tabBtns.forEach((btn) => {
        const lang = btn.getAttribute('data-search-tab');
        if (lang === activeLang) {
          btn.className = 'px-2.5 py-1 text-xs font-semibold rounded-md bg-blue-600 text-white transition-colors';
        } else {
          btn.className = 'px-2.5 py-1 text-xs font-medium rounded-md text-slate-600 hover:text-slate-900 hover:bg-slate-200 transition-colors';
        }
      });
    }

    function performSearch() {
      const q = input.value.trim();
      if (!q) {
        resultsContainer.innerHTML = '';
        if (countBadge) countBadge.textContent = '';
        selectedIndex = -1;
        return;
      }

      const rawResults = search(q, activeLang);
      const queryTokens = tokenize(q);

      if (rawResults.length === 0) {
        const noResultsMsg = modal.getAttribute('data-msg-empty') || '검색 결과가 없습니다.';
        resultsContainer.innerHTML = `
          <div class="py-12 text-center text-slate-400 text-sm">
            <svg class="w-8 h-8 mx-auto mb-3 opacity-40" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"></path>
            </svg>
            <p>${noResultsMsg}</p>
          </div>
        `;
        if (countBadge) countBadge.textContent = '0';
        selectedIndex = -1;
        return;
      }

      if (countBadge) countBadge.textContent = rawResults.length;

      let html = '<ul class="divide-y divide-slate-100">';
      rawResults.forEach((res, idx) => {
        const doc = res.document;
        const titleHl = highlight(doc.title, queryTokens);
        const summaryHl = highlight(doc.summary, queryTokens);
        const langBadge = doc.lang === 'en' ? '<span class="text-[10px] uppercase font-bold tracking-wider px-1.5 py-0.5 rounded bg-amber-100 text-amber-800">EN</span>' : '';

        html += `
          <li data-index="${idx}" class="search-item group cursor-pointer transition-colors p-3.5 hover:bg-blue-50/60 rounded-xl">
            <a href="${doc.url}" class="block">
              <div class="flex items-center gap-2 mb-1">
                <span class="text-xs font-semibold px-2 py-0.5 rounded-full bg-slate-100 text-slate-600 group-hover:bg-blue-100 group-hover:text-blue-700 transition-colors">
                  ${escapeHTML(doc.category || 'General')}
                </span>
                ${langBadge}
                <span class="text-xs text-slate-400 ml-auto">${escapeHTML(doc.date || '')}</span>
              </div>
              <h4 class="text-sm font-bold text-slate-900 group-hover:text-blue-600 transition-colors mb-1">
                ${titleHl}
              </h4>
              <p class="text-xs text-slate-500 line-clamp-2 leading-relaxed">
                ${summaryHl}
              </p>
            </a>
          </li>
        `;
      });
      html += '</ul>';
      resultsContainer.innerHTML = html;
      selectedIndex = -1;
    }

    // 키보드 내비게이션
    function handleKeyDown(e) {
      const items = resultsContainer.querySelectorAll('.search-item');
      if (items.length === 0) return;

      if (e.key === 'ArrowDown') {
        e.preventDefault();
        selectedIndex = (selectedIndex + 1) % items.length;
        updateSelectedHighlight(items);
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        selectedIndex = (selectedIndex - 1 + items.length) % items.length;
        updateSelectedHighlight(items);
      } else if (e.key === 'Enter') {
        if (selectedIndex >= 0 && items[selectedIndex]) {
          const link = items[selectedIndex].querySelector('a');
          if (link) link.click();
        }
      }
    }

    function updateSelectedHighlight(items) {
      items.forEach((item, idx) => {
        if (idx === selectedIndex) {
          item.classList.add('bg-blue-50', 'ring-1', 'ring-blue-300');
          item.scrollIntoView({ block: 'nearest' });
        } else {
          item.classList.remove('bg-blue-50', 'ring-1', 'ring-blue-300');
        }
      });
    }

    // 이벤트 리스너 등록
    openBtns.forEach((btn) => btn.addEventListener('click', openModal));
    if (closeBtn) closeBtn.addEventListener('click', closeModal);

    // 모달 배경 클릭 시 닫기
    modal.addEventListener('click', (e) => {
      if (e.target === modal) closeModal();
    });

    // 검색어 입력 디바운스
    let debounceTimer = null;
    input.addEventListener('input', () => {
      clearTimeout(debounceTimer);
      debounceTimer = setTimeout(performSearch, 80);
    });

    input.addEventListener('keydown', handleKeyDown);

    // 언어 필터 탭 클릭
    tabBtns.forEach((btn) => {
      btn.addEventListener('click', () => {
        activeLang = btn.getAttribute('data-search-tab');
        updateActiveTabUI();
        performSearch();
      });
    });

    // 전역 단축키 (Cmd+K, Ctrl+K, /)
    window.addEventListener('keydown', (e) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        if (modal.classList.contains('hidden')) {
          openModal();
        } else {
          closeModal();
        }
      } else if (e.key === '/' && modal.classList.contains('hidden')) {
        const activeTag = document.activeElement ? document.activeElement.tagName : '';
        if (activeTag !== 'INPUT' && activeTag !== 'TEXTAREA') {
          e.preventDefault();
          openModal();
        }
      } else if (e.key === 'Escape' && !modal.classList.contains('hidden')) {
        closeModal();
      }
    });
  }

  // DOM 로드 시 초기화
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initSearchModal);
  } else {
    initSearchModal();
  }
})();
