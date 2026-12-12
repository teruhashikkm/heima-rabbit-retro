import { useIntersectionObserver } from '@vueuse/core'
import type { App } from 'vue'

export const lazyPlugin = {
    install(app:App) {
        app.directive('img-lazy', 
            {
                mounted(el, binding, _) {
                    if (!binding.value) return;
                    const { stop } = useIntersectionObserver(
                        el,
                        (entries, _) => {
                            if (entries[0]?.isIntersecting) {
                                el.src = binding.value;
                                stop()
                            }
                        },
                    )
                }
            }
        )
    }
    
}