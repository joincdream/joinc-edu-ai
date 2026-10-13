# [TP-8] BM25 기반 정적 Full-Text 검색 엔진 도입 작업 계획서

> 💡 **핵심 가치 제안 (Executive Value Proposition)**  
> **"런타임 검색 서버(Elasticsearch/Meilisearch 등)를 전혀 두지 않는 100% Pure Static 호스팅의 장점을 보존하면서, 빌드 타임의 Go 초고속 인덱싱 파이프라인과 브라우저의 초경량 Pure JS BM25 엔진을 결합하여 수 밀리초(ms) 이내의 즉각적인 전문 검색 및 무결한 CJK(한국어) 검색 경험을 제공합니다."**

---

## 0. 작업 배경 및 원칙 (Strict Guardrails)

### 0.1 왜 CJK Bi-gram + BM25인가?
1. **단순 문자열 매칭의 한계 극복**: 단순 `includes`나 TF-IDF는 문서 길이와 용어 포화도를 보정하지 못해 장문 포스트가 과도하게 랭크되는 왜곡이 발생합니다. BM25는 확률적 정보 검색(IR) 표준 랭킹 알고리즘으로 정확한 연관도를 산출합니다.
2. **100% Pure Static & Zero-Ops (P-01) 준수**: 외부 유료 검색 SaaS(Algolia 등)나 백엔드 컨테이너 없이 GitHub Pages CDN 상에서 완벽히 자족적인 정적 자산으로 배포·동작합니다.
3. **무거운 형태소 사전 배제 (Zero-Dictionary)**: 한국어(CJK) 교착어 특성을 처리하기 위해 수십 MB의 MeCab 사전을 브라우저로 내려받는 대신, **Bi-gram(2글자 슬라이딩 윈도우) + 공백 분절 하이브리드 토크나이징**을 적용하여 인덱스 크기를 수백 KB 수준으로 억제합니다.

### 0.2 작업 철칙 (Hard Boundaries)
* 🛡️ **[원칙 1] 3계층 엄격 격리 준수**:
  - 콘텐츠(`posts/`): 일체 변경 없음
  - 엔진(`tools/site-cli/`): 순수 데이터 추출, 텍스트 정제, 역색인 컴파일(`internal/search`)만 담당하며 특정 UI 스타일 종속성을 배제
  - 템플릿(`templates/`): 검색창 컴포넌트, 키보드 인터랙션, 모달 스타일, `messages.yaml` 다국어 바인딩만 담당
* ⚡ **[원칙 2] 초기 번들 오버헤드 통제 (Zero External Toolchain)**:
  - 거대한 Go WASM 런타임(2~5MB)이나 Rust 등 추가 컴파일러 의존성을 전면 배제하고, **2~3KB 수준의 무의존성(Zero-Dependency) 초경량 Pure JavaScript BM25 클라이언트**를 채택하여 번들 크기를 극소화하고 첫 페이지 로딩 성능 저하를 방지합니다.
* 💬 **[원칙 3] UI 텍스트 외재화 (P-03)**:
  - 플레이스홀더, '검색 결과 없음', '단축키 안내' 등 모든 텍스트는 `messages.yaml` 변수로 관리합니다.
* 🌐 **[원칙 4] 언어 컨텍스트 격리 및 중복 방지 (Language Isolation & Zero-Duplication)**:
  - 영문 문서는 한글 원본의 번역본이므로 키워드 검색 시 동일 포스트가 한/영 쌍둥이로 중복 노출되는 피로감을 차단합니다.
  - 현재 페이지/사용자의 언어 환경(`ko` 또는 `en`)을 감지하여 해당 언어 문서를 기본으로 필터링하고 검색 결과를 렌더링합니다. (필요 시 모달 내 언어 전환 탭 지원)

---

## 1. 기본 정보 및 매핑

* **Jira 티켓**: [TP-8](https://joincdream.atlassian.net/browse/TP-8)
* **담당 서브시스템** (`docs/okf/site-cli.md` 기준):
  * `search_indexer` (`tools/site-cli/internal/search/`): 신규 서브시스템
  * `site_builder` (`tools/site-cli/internal/builder/`): 빌드 파이프라인 결합
  * `template_engine` (`templates/`): 검색 모달 UI 및 클라이언트 스크립트
* **주요 타깃 파일 및 디렉터리**:
  * `tools/site-cli/internal/search/types.go` (인덱스 구조체 및 스키마 계약)
  * `tools/site-cli/internal/search/tokenizer.go` (CJK Bi-gram & 영문 단어 토크나이저)
  * `tools/site-cli/internal/search/indexer.go` (마크다운 파싱, HTML/코드블록 정제, 역색인 컴파일러)
  * `tools/site-cli/internal/search/tokenizer_test.go`
  * `tools/site-cli/internal/search/indexer_test.go`
  * `tools/site-cli/internal/builder/builder.go` (정적 사이트 빌드 시 `dist/search/index.json` 산출 파이프라인 연결)
  * `templates/<theme>/components/SearchModal.svelte` (또는 HTML 템플릿 컴포넌트)
  * `templates/<theme>/assets/js/search-client.js` (초경량 Pure JS BM25 검색 엔진 클라이언트)
  * `templates/<theme>/messages.yaml` (검색 관련 다국어 UI 메시지 키 추가)

---

## 2. 시스템 아키텍처 및 데이터 흐름

```mermaid
flowchart TD
    classDef default font-family:Pretendard,sans-serif,font-size:13px;
    classDef engine fill:#eff6ff,stroke:#2563eb,color:#1e3a8a,font-weight:bold,rx:8px;
    classDef data fill:#f8fafc,stroke:#64748b,color:#0f172a,rx:8px;
    classDef client fill:#f0fdf4,stroke:#059669,color:#064e3b,font-weight:bold,rx:8px;

    subgraph ENGINE ["<b>빌드 타임 (tools/site-cli internal/search)</b>"]
        direction TB
        E1["📄 마크다운 본문 파싱 & Frontmatter 로딩"]:::engine
        E2["🧹 텍스트 정제<br/><small>HTML 태그, 코드블록, KaTeX 수식, 마크다운 기호 제거</small>"]:::engine
        E3["✂️ CJK Bi-gram & 공백 분절 토크나이저"]:::engine
        E4["📦 역색인(Inverted Index) 및 메타데이터 컴파일"]:::engine
        E1 --> E2 --> E3 --> E4
    end

    subgraph OUTPUT ["<b>정적 배포 산출물 (dist/search/)</b>"]
        direction TB
        O1["📄 search-index.json<br/><small>문서 메타데이터 + 역색인 딕셔너리</small>"]:::data
    end

    subgraph RUNTIME ["<b>브라우저 런타임 (templates)</b>"]
        direction TB
        R1["⌨️ 키보드 인터랙션 (Cmd+K / '/')"]:::client
        R2["📥 인덱스 지연 로딩 (On-Demand Fetch search-index.json)"]:::client
        R3["⚡ Pure JS BM25 스코어링 & 연관도 정렬 (1~3ms)"]:::client
        R4["🎯 키워드 하이라이팅 및 결과 카드 렌더링"]:::client
        R1 --> R2 --> R3 --> R4
    end

    E4 -->|"make build"| OUTPUT
    OUTPUT -->|"GitHub Pages CDN"| RUNTIME

    linkStyle default stroke:#64748b,stroke-width:1.5px;
```

---

## 3. 인덱스 데이터 계약 (Data Contract)

빌더 엔진과 프론트엔드 간의 의존성을 분리하기 위해 `search-index.json` 스키마를 엄격하게 정의합니다. 언어별 격리를 위해 각 문서에 `lang` 속성을 필수로 포함합니다.

```json
{
  "version": "1.0.0",
  "generated_at": "2026-10-12T23:50:00Z",
  "documents": [
    {
      "id": 1,
      "lang": "ko",
      "title": "코딩 에이전트의 자율성을 다시 묻다",
      "url": "/posts/redefining-ai-coding-agent-autonomy/",
      "category": "Software Engineering",
      "summary": "에이전트 자율성에 대한 마케팅적 수사와...",
      "date": "2026-09-26",
      "length": 420
    },
    {
      "id": 2,
      "lang": "en",
      "title": "Redefining AI Coding Agent Autonomy",
      "url": "/posts/en/redefining-ai-coding-agent-autonomy/",
      "category": "Software Engineering",
      "summary": "Beyond the marketing rhetoric of agent autonomy...",
      "date": "2026-09-26",
      "length": 380
    }
  ],
  "index": {
    "에이": [1],
    "이전": [1],
    "전트": [1],
    "자율": [1],
    "율성": [1],
    "autonomi": [1, 2]
  }
}
```

---

## 4. 단계별 상세 실행 계획 (Phased Implementation Roadmap)

### Phase 1: Go 엔진 내 텍스트 정제기 및 CJK Bi-gram 토크나이저 구축
- [x] `internal/search/types.go`에 인덱스 및 도큐먼트 DTO 정의 (`Lang` 필드 포함)
- [x] `internal/search/sanitizer.go`: 마크다운 문법(헤딩 기호, 링크, 이미지 태그, 코드블록, KaTeX 수식 등)을 순수 검색 텍스트로 정제하는 스트리퍼 구현
- [x] `internal/search/tokenizer.go`: 영문 소문자 정규화 + 한글/한자 CJK 2글자 슬라이딩 윈도우(Bi-gram) 생성기 구현
- [x] 포스트 Frontmatter 또는 경로 규칙(`/en/` 등)으로부터 `lang` 식별 로직 연동
- [x] 단위 테스트 작성 (`tokenizer_test.go`, `sanitizer_test.go`)

### Phase 2: 검색 인덱서 컴파일러 및 빌더 파이프라인 결합
- [x] `internal/search/indexer.go`: 전체 포스트를 순회하며 도큐먼트 ID 매핑 및 역색인(Inverted Index) 맵 생성
- [x] `internal/builder/builder.go`: 빌드 완료 시점에 `dist/search/search-index.json` 생성 로직 연결
- [x] 인덱스 크기 최적화 (불필요한 공백 제거, Gzip 친화적 구조화)
- [x] `go test ./internal/search/...` 및 `make build` 검증

### Phase 3: 브라우저 런타임 Pure JS BM25 검색 엔진 연동
- [x] 2~3KB 크기의 무의존성(Zero-Dependency) Pure JS BM25 스코어러 클라이언트 구현
- [x] 검색창 최초 포커스 시점에 비동기 지연 로딩(On-Demand Fetching `search-index.json`) 처리
- [x] 현재 활성 언어 환경(`document.documentElement.lang` 또는 URL 경로) 기반 기본 필터링 로직 구현 (한/영 쌍둥이 문서 중복 노출 차단)
- [x] 쿼리 입력에 대한 실시간 BM25 스코어링 및 검색 결과 상위 N건 정렬 로직 구축

### Phase 4: UI/UX 검색 모달 및 키보드 단축키, 다국어 바인딩
- [x] 검색 모달 컴포넌트(`templates/default-light/base.html` 및 `search-client.js`) 제작
- [x] 전역 키보드 단축키(`Cmd+K`, `Ctrl+K`, `/`, `ESC`) 이벤트 리스너 연결
- [x] Google Labs `DESIGN.md` 및 WCAG AA 기준 명도 대비(Contrast Ratio 4.5:1) 준수
- [x] `templates/<theme>/messages.yaml`에 다국어 UI 메시지 키 등록:
  - `search_placeholder`: "제목, 태그, 본문 내용 검색 (Cmd+K)"
  - `search_no_results`: "검색 결과가 없습니다."
  - `search_results_count`: "{count}개의 결과"
  - `search_tab_ko`: "한국어"
  - `search_tab_en`: "English"

### Phase 5: 종단간(E2E) 통합 검증 및 성능 측정
- [x] 한글 단어 검색("자율성", "에이전트", "하네스") 정확도 및 하이라이팅 검증
- [x] 영문/기술 용어 검색("BM25", "OpenAPI", "Markdown") 검증
- [x] **다국어 중복 방지 검증**: 한글 페이지에서 검색 시 영문 번역본이 중복 노출되지 않고 한글 문서만 노출되는지 확인
- [x] **영문 페이지 매칭 검증**: 영문 페이지(`/en/...`)에서 검색 시 영문 번역본이 우선 매칭되는지 확인
- [x] 인덱스 파일 크기(gzip 기준 200KB 이하) 및 검색 쿼리 응답 시간(< 10ms) 측정

---

## 5. 완료 기준 (Definition of Done)

- [x] `cd tools/site-cli && go test -v ./internal/search/...` 100% 통과
- [x] `make build` 실행 시 `dist/search/search-index.json` 정상 생성
- [x] 브라우저에서 `Cmd+K` 입력 시 검색 모달이 부드럽게 열리고 한글/영문 검색 결과가 정확히 노출
- [x] 한글/영문 페이지 환경에 맞춰 해당 언어의 문서만 기본 결과로 노출되어 쌍둥이 중복이 없을 것
- [x] 검색 모달의 닫기(`ESC`, 배경 클릭) 및 키보드 이동(`ArrowUp`, `ArrowDown`, `Enter`) 완벽 동작
- [x] `messages.yaml` 외 하드코딩된 UI 문자열이 없을 것
