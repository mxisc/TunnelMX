include $(TOPDIR)/rules.mk

PKG_NAME:=lanrelay
PKG_VERSION:=0.1.0
PKG_RELEASE:=4

include $(INCLUDE_DIR)/package.mk

ISTORE_META_DIR:=$(if $(CONFIG_USE_APK),lib/apk/meta,usr/lib/opkg/meta)

define Package/lanrelay
  SECTION:=net
  CATEGORY:=Network
  TITLE:=TunnelMX tunnel agent
endef

define Package/lanrelay/conffiles
/etc/lanrelay/agent.json
endef

define Build/Prepare
endef

define Build/Compile
endef

define Package/lanrelay/install
	$(INSTALL_DIR) $(1)/usr/bin $(1)/etc/init.d $(1)/etc/lanrelay $(1)/usr/libexec $(1)/usr/share/luci/menu.d $(1)/usr/share/rpcd/acl.d $(1)/www/luci-static/resources/view/tunnelmx $(1)/www/luci-static/resources/app-icons $(1)/$(ISTORE_META_DIR)
	$(INSTALL_BIN) ./files/lanrelay $(1)/usr/bin/lanrelay
	$(INSTALL_BIN) ./files/lanrelay.init $(1)/etc/init.d/lanrelay
	$(INSTALL_BIN) ./files/tunnelmx-status.sh $(1)/usr/libexec/tunnelmx-status
	$(INSTALL_DATA) ./files/luci-menu.json $(1)/usr/share/luci/menu.d/luci-app-tunnelmx.json
	$(INSTALL_DATA) ./files/luci-acl.json $(1)/usr/share/rpcd/acl.d/luci-app-tunnelmx.json
	$(INSTALL_DATA) ./files/luci-view-status.js $(1)/www/luci-static/resources/view/tunnelmx/status.js
	$(INSTALL_DATA) ./files/tunnelmx.png $(1)/www/luci-static/resources/app-icons/tunnelmx.png
	$(INSTALL_DATA) ./files/tunnelmx.json $(1)/$(ISTORE_META_DIR)/tunnelmx.json
	if [ -f ./files/bootstrap.json ]; then $(INSTALL_DATA) ./files/bootstrap.json $(1)/etc/lanrelay/bootstrap.json; fi
endef

define Package/lanrelay/postinst
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache* /tmp/luci-modulecache/* /tmp/cache/istore/installed.json
[ -d /usr/lib/opkg/meta ] && touch /usr/lib/opkg/meta
[ -d /lib/apk/meta ] && touch /lib/apk/meta
[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay enable >/dev/null 2>&1 || true
[ -x /etc/init.d/lanrelay ] && /etc/init.d/lanrelay restart >/dev/null 2>&1 || true
exit 0
endef

define Package/lanrelay/postrm
#!/bin/sh
[ -n "$${IPKG_INSTROOT}" ] && exit 0
rm -rf /tmp/luci-indexcache* /tmp/luci-modulecache/* /tmp/cache/istore/installed.json
[ -d /usr/lib/opkg/meta ] && touch /usr/lib/opkg/meta
[ -d /lib/apk/meta ] && touch /lib/apk/meta
[ -x /etc/init.d/rpcd ] && /etc/init.d/rpcd reload >/dev/null 2>&1 || true
exit 0
endef

$(eval $(call BuildPackage,lanrelay))
