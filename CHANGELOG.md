# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial project structure with dual-mode architecture
- Core packages: mapper, builder, driver, generator, refcache
- Command-line tools: goorm, generator
- Examples and documentation

### Core Features
- **Dual-mode architecture**: Reflection mode for development, generated code mode for production
- **Automatic code generation**: Background generation of optimized code
- **Hash verification**: Structural hash checking for consistency
- **Partial rollback**: Per-structure fallback in auto mode
- **Strict mode**: Error reporting when generated code is missing in ModeGenerated

### Modes
- `ModeReflect`: Reflection with caching (development convenience)
- `ModeGenerated`: Strict generated code only (production performance)
- `ModeAuto`: Intelligent switching between modes (default)

### Database Support
- MySQL driver with proper dialect support
- PostgreSQL driver with dialect support
- SQLite basic support

### Additional Packages
- Cache layer with multiple backend support
- Repository pattern implementation
- Database migration utilities
- Query analyzer and performance monitoring
- Event system for operation hooks
- Concurrency control and optimistic locking
- Test fixture management
- Structured logging

## [0.1.0] - 2026-03-08

### Added
- Initial release of GoORM
- Complete dual-mode implementation
- All core packages functional
- Basic documentation and examples
- Command-line toolchain (`goorm` command)

### Technical Details
- **Mapper package**: Dual-mode metadata management with hash verification
- **Builder package**: Fluent query builder API
- **Generator package**: AST-based code generation with structural hashing
- **Refcache package**: Reflection-based metadata with caching and auto-generation triggers
- **Driver package**: Database abstraction layer with multiple driver support

### Security
- Hash verification prevents using outdated generated code
- Clear error messages guide users to regenerate code when needed
- No silent failures in strict mode

### Performance
- Reflection mode uses caching to minimize overhead
- Generated code mode provides zero-reflection performance
- Auto mode intelligently chooses optimal implementation per structure

## Notes

This project follows semantic versioning. Version 0.x.y indicates initial development
where the public API should not be considered stable.

For migration guides and detailed upgrade instructions, see the project documentation.