#!/bin/bash

#set -x

DESTDIR=$(sed 's/\/$//' <<< ${1:-'.'})
eval $(awk -F'.' '{print "mjr="$1" mdl="$2" mnr="$3}' <<< ${CI_COMMIT_TAG:-$(apt update -qq 2>/dev/null; apt install -y -qq git && git describe --tags --abbrev=0)})
VERSION="$(sed 's/^[^0-9]*//' <<< ${mjr}).${mdl}.$(sed 's/^\([0-9]*\).*/\1/' <<< ${mnr})"
[[ "${VERSION}" == ".." ]] && VERSION=${TOPLEVEL}${PATCHLEVEL:+.${PATCHLEVEL}${SUBLEVEL:+.${SUBLEVEL}}}
echo "VERSION: ${VERSION}"
COMPAT=$(apt policy base-files 2>/dev/null|awk '/\*\*\*/ {print $2}')

mkdir -p ${DESTDIR}/debian/source

# =======================================================
# ======================== arch =========================
# =======================================================
cat <<EOF>${DESTDIR}/debian/arch
${ARCH}
EOF

# =======================================================
# ======================= control =======================
# =======================================================
cat <<EOF>${DESTDIR}/debian/control
Source: ${CI_PROJECT_NAME}
Section: extra
Priority: optional
Maintainer: DevopsTeam <devops@nnz.ru>
Build-Depends: debhelper-compat (= ${COMPAT%%.*})
Standards-Version: 4.7.0
Rules-Requires-Root: no

Package: ${CI_PROJECT_NAME}
Architecture: ${ARCH}
Description: RTU Modbus Bridge (modlink) - Bridges Modbus TCP polling to RTU serial interface.
EOF

# =======================================================
# ====================== copyright ======================
# =======================================================
cat <<EOF>${DESTDIR}/debian/copyright
EOF

# =======================================================
# ============ postinst postrm preinst prerm ============
# =======================================================
script=postinst
cat <<EOF > "${DESTDIR}/debian/${script}"
#!/bin/sh

set -e

exit 0
EOF
chmod 755 "${DESTDIR}/debian/${script}"

# =======================================================
# ======================== rules ========================
# =======================================================
cat <<EOF>${DESTDIR}/debian/rules
#!/usr/bin/make -f

export DH_VERBOSE = 1
export DESTDIR=\$(CURDIR)/debian/${CI_PROJECT_NAME}${EXTRAVERSION:+.${EXTRAVERSION}}

%:
	dh \$@

override_dh_auto_build:
override_dh_auto_test:
override_dh_auto_install:
	install -m755 -Dt \${DESTDIR}/usr/bin build/${CI_PROJECT_NAME} 
EOF

# =======================================================
# ======================= format ========================
# =======================================================
cat <<EOF>${DESTDIR}/debian/source/format
3.0 (quilt)
EOF

# =======================================================
# ===================== versionup =======================
# =======================================================
UP=$(versionup ${CODENAME} ${CI_PROJECT_NAME} ${SUFFIX})

# =======================================================
# ===================== changelog =======================
# =======================================================
cat <<EOF>${DESTDIR}/debian/changelog
${CI_PROJECT_NAME} (${VERSION}-${SUFFIX}${UP}) $([[ ${CODENAME} == "sid" ]] && echo un)stable; urgency=medium

  * Release ${CI_PROJECT_NAME^^}.

 -- DevopsTeam <devops@nnz.ru>  $(date -R)
EOF
