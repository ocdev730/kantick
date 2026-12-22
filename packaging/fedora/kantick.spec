%{!?kantick_version:%{error:kantick_version must be defined (use packaging/fedora/build-rpm.sh)}}

Name:           kantick
Version:        %{kantick_version}
Release:        1%{?dist}
Summary:        Kanban task manager with time tracking
License:        MIT
Source0:        KanTick
Source1:        com.kantick.app.desktop
Source2:        com.kantick.app.svg
Source3:        com.kantick.app.png
Source4:        LICENSE
Source5:        THIRD_PARTY_NOTICES.md
ExclusiveArch:  x86_64
Requires:       gtk4
Requires:       webkitgtk6.0
%global debug_package %{nil}

%description
KanTick is a desktop Kanban board with time tracking, audit log, metrics,
themes and attachments, built with Wails v3, GTK4 and WebKitGTK 6.0.

%prep
# The Fedora binary is built before rpmbuild by packaging/fedora/build-rpm.sh.

%build
# Nothing to compile here; the Go/Wails binary is supplied as Source0.

%install
install -D -p -m 0755 %{SOURCE0} %{buildroot}%{_bindir}/KanTick
install -D -p -m 0644 %{SOURCE1} %{buildroot}%{_datadir}/applications/com.kantick.app.desktop
install -D -p -m 0644 %{SOURCE2} %{buildroot}%{_datadir}/icons/hicolor/scalable/apps/com.kantick.app.svg
install -D -p -m 0644 %{SOURCE3} %{buildroot}%{_datadir}/pixmaps/com.kantick.app.png
install -D -p -m 0644 %{SOURCE4} %{buildroot}%{_licensedir}/kantick/LICENSE
install -D -p -m 0644 %{SOURCE5} %{buildroot}%{_licensedir}/kantick/THIRD_PARTY_NOTICES.md

%files
%{_bindir}/KanTick
%{_datadir}/applications/com.kantick.app.desktop
%{_datadir}/icons/hicolor/scalable/apps/com.kantick.app.svg
%{_datadir}/pixmaps/com.kantick.app.png
%license %{_licensedir}/kantick/LICENSE
%license %{_licensedir}/kantick/THIRD_PARTY_NOTICES.md

%changelog
* Thu Dec 17 2026 KanTick <noreply@kantick.local> - 0.0.1-1
- Initial Fedora package
