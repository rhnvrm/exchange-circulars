# exchangecirculars.com - Living Dataset

[exchangecirculars.com](https://exchangecirculars.com) · [GitHub](https://github.com/rhnvrm/exchange-circulars)

A living dataset of regulatory circulars from NSE, BSE, SEBI, RBI, MSEI, and India INX, continuously updated through automated RSS feed processing and LLM-powered content extraction.

## Data Sources

Regulatory circulars from official sources:

- **NSE** - Trading circulars, market updates, regulatory changes
- **BSE** - Listing requirements, compliance notices, market rules  
- **SEBI** - Policy changes, investor guidelines, regulatory frameworks
- **RBI** - Press releases, banking notifications, monetary policy, and financial regulation
- **MSEI** - Metropolitan Stock Exchange of India circulars ([official source](https://www.msei.in/rss/rss?type=circular))
- **MCX** - Multi Commodity Exchange circulars from all eight category feeds
- **India INX** - India International Exchange (IFSC) circulars ([official source](https://www.indiainx.com/markets/Circulars.aspx))

India INX monitoring reads the default latest-circulars table and processes its linked PDFs. It does not drive ASP.NET pagination or historical search filters; circulars that leave that listing before a successful run may require a separate backfill. The exchange circular number, segment, exchange category (`exchange_category`), and product are preserved in frontmatter.

## How the Living Dataset Works

The dataset updates automatically every 30 minutes via GitHub Actions:

1. **Scheduled Execution** - GitHub Actions runs `update-circulars.yml` every 30 minutes (or on manual trigger), with independent NSE, BSE, SEBI, RBI, MSEI, and India INX jobs. A failed job does not cancel the others; failed jobs can be retried separately.
2. **Environment Setup** - Nix development environment provides Python, uv, Gemini CLI, and Go
3. **Pipeline Execution** - Each job runs `just pipeline <source>` for its own source. Locally, `just pipeline` still processes all sources.
4. **Content Processing** - Python scripts download PDFs, extract text, and use Gemini AI for analysis
5. **Dataset Updates** - Each job commits only its source's structured markdown files and rebases before pushing to preserve concurrent updates. Overlapping runs for the same source are serialized.

All processing happens in the cloud using GitHub's infrastructure - no local setup required for the dataset to stay current.

Each circular is stored as a markdown file with YAML frontmatter containing source, date, impact level, affected stocks, and AI-generated categorization.

## Repository Structure

```
├── cmd/server/             # Go web server (main application)
├── internal/               # Go server internals
│   ├── content/           # Content loading and indexing
│   ├── handlers/          # HTTP handlers (RSS, etc.)
│   ├── search/            # Typesense search integration
│   └── templates/         # HTML templates
├── scripts/                # Python processing pipeline
├── config/                 # Configuration files
├── hugo-site/content/      # Processed dataset (markdown files)
│   └── circulars/
│       ├── nse/           # NSE circulars by year
│       ├── bse/           # BSE circulars by year
│       ├── sebi/          # SEBI circulars by year
│       ├── rbi/           # RBI releases and notifications by year
│       ├── msei/          # MSEI circulars by year
│       ├── mcx/           # MCX circulars by year
│       └── indiainx/      # India INX circulars by year
├── static/css/             # Stylesheets
└── .github/workflows/      # GitHub Actions for automation
```

## Documentation

Complete documentation is available in the [`docs/`](./docs/) directory:

- **[Server Guide](./docs/server.md)** - Running and deploying the Go server
- **[Configuration](./docs/configuration.md)** - Environment variables and settings
- **[Search Setup](./docs/search-setup.md)** - Setting up Typesense search
- **[Migration Roadmap](./docs/migration-roadmap.md)** - Hugo → Go migration status
- **[Development](./docs/development.md)** - Development workflow and contributing
- **[Implementation Notes](./docs/implementation.md)** - Technical details and architecture

For a quick start, see the commands below.

## Development

**Quick start:**
```bash
just serve              # Start development server
just serve-with-search  # Start server with Typesense search
just build              # Build production binary
```

See `justfile` for all available commands or check the [Development Guide](./docs/development.md) for detailed instructions.

## Contributing

Contributions welcome! You can:

- Improve the processing pipeline (RSS parsing, document extraction, LLM prompts)
- Fix data issues or incorrectly processed circulars
- Enhance the website design or functionality
- Add new features (search, filtering, analysis)
- Improve documentation

See the [Development Guide](./docs/development.md) for setup instructions and contribution workflow.

**Issues**: [GitHub Issues](https://github.com/rhnvrm/exchange-circulars/issues)

## License

The software and associated documentation are licensed under the [MIT License](./LICENSE).
Third-party circulars, PDFs, and quoted or extracted source content are excluded
and remain subject to their respective owners' rights and terms.
