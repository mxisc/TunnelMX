include $(TOPDIR)/rules.mk

PKG_NAME:=lanrelay
PKG_VERSION:=0.1.0
PKG_RELEASE:=2

include $(INCLUDE_DIR)/package.mk

define Package/lanrelay
  SECTION:=net
  CATEGORY:=Network
  TITLE:=TunnelMX tunnel agent
  DEPENDS:=+ca-bundle
endef

define Package/lanrelay/conffiles
/etc/lanrelay/agent.json
endef

define Build/Prepare
endef

define Build/Compile
endef

define Package/lanrelay/install
	$(INSTALL_DIR) $(1)/usr/bin $(1)/etc/init.d $(1)/etc/lanrelay
	$(INSTALL_BIN) ./files/lanrelay $(1)/usr/bin/lanrelay
	$(INSTALL_BIN) ./files/lanrelay.init $(1)/etc/init.d/lanrelay
	if [ -f ./files/bootstrap.json ]; then $(INSTALL_DATA) ./files/bootstrap.json $(1)/etc/lanrelay/bootstrap.json; fi
endef

$(eval $(call BuildPackage,lanrelay))
