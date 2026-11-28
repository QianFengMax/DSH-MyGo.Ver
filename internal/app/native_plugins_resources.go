package app

import "dsh-mygo/internal/plugins/nativeplugin"

// nativeResourceService is the desktop's sole resource owner. VM faces and the
// sidebar domain borrow this instance; disposing a VM never disposes the owner.
type nativeResourceService struct{ *nativeplugin.ResourceRegistry }

func newNativeResourceService() *nativeResourceService {
	return &nativeResourceService{ResourceRegistry: nativeplugin.NewResourceRegistry()}
}
func (a *desktop) nativeResourcesService() *nativeResourceService {
	if a.nativeResources == nil {
		a.nativeResources = newNativeResourceService()
	}
	return a.nativeResources
}
