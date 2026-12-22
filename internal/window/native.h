#ifndef EASE_NATIVE_H
#define EASE_NATIVE_H
#include <stdint.h>
#include <stdlib.h>
typedef void* W;
int init_native(void);
int brand_init(const void* data, size_t length);
W brand_image(int pixels);
void icon_path(const char* path);
void icon_plasma_theme(const char* name);
W try_image(const char* name);
W win(void); W box(int vertical,int spacing); W label(const char* s); W button(const char* s,int id); W entry(void); W combo(void); W image(const char* s); W scroll(void); W separator(void); W textview(const char* s); W spinner(void);
void add(W parent,W child); void pack(W parent,W child,int expand,int end); void margin(W w,int m); void size(W w,int x,int y); void css(W w,const char* s); void uncss(W w,const char* s); void text(W w,const char* s); void wrap(W w); void alignleft(W w); void sensitive(W w,int b); void show(W w); void destroy(W w); void clear(W w); void comboadd(W w,const char* s); void comboset(W w,int i); int comboindex(W w); const char* entrytext(W w); void entryplaceholder(W w,const char* s); void connectchange(W w,int id); void scrollpolicy(W w); void windowshow(W w); int tick(void); int event(void); int closing(void); void closeok(void); char* choose(W w); int confirm(W w,const char* title,const char* body,const char* yes); void message(W w,const char* title,const char* body); void release(char* p); void setupdrop(W w); char* droppath(void);
/* Native installer controls */
W installerwin(void);
void fit_installer(W w);
W symbol(const char* name,int pixels);
void top(W w);
void homogeneous(W w);
W expander(const char* title);
W progressbar(void);
void pulse(W w);
void fraction(W w,double f);
void logupdate(W w,const char* s);
void center(W w);
void expandwidth(W w);
void settitle(W w,const char* s);
void ellipsize(W w);
void middle(W w);
void tooltip(W w,const char* s);
void entryset(W w,const char* s);
void connectsearch(W w,int id);
#endif
