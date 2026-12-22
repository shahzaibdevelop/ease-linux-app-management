#include "native.h"
#include <dlfcn.h>
#include <string.h>
static W lib, brand_pixbuf, plasma_theme; static int events[4096],head,tail,close_requested; static char* dropped;
#define F(ret,name,args) ((ret(*)args)dlsym(lib,#name))
#define V(name,args,call) F(void,name,args) call
static void queue(int id){if ((tail+1)%4096!=head){events[tail]=id;tail=(tail+1)%4096;}}
static void clicked(W w,W data){queue((int)(intptr_t)data);}
static int closecb(W w,W event,W data){close_requested=1;return 1;}
static void signal(W w,const char* s,W cb,W data){F(unsigned long,g_signal_connect_data,(W,const char*,W,W,W,int))(w,s,cb,data,NULL,0);}
int init_native(void){lib=dlopen("libgtk-3.so.0",RTLD_NOW|RTLD_GLOBAL);if(!lib)return 1;if(!F(int,gtk_init_check,(int*,char***))(NULL,NULL))return 2;return 0;}
/* Decode the embedded PNG once; keep the original for all native widgets. */
int brand_init(const void* data, size_t length){
 W loader=F(W,gdk_pixbuf_loader_new,(void))();
 int written=F(int,gdk_pixbuf_loader_write,(W,const void*,size_t,W))(loader,data,length,NULL);
 int closed=F(int,gdk_pixbuf_loader_close,(W,W))(loader,NULL);
 if(written&&closed){W pix=F(W,gdk_pixbuf_loader_get_pixbuf,(W))(loader);if(pix)brand_pixbuf=F(W,g_object_ref,(W))(pix);}
 V(g_object_unref,(W),(loader));
 if(!brand_pixbuf)return 0;
 V(gtk_window_set_default_icon,(W),(brand_pixbuf));
 return 1;
}
W brand_image(int pixels){
 W pix=F(W,gdk_pixbuf_scale_simple,(W,int,int,int))(brand_pixbuf,pixels,pixels,2);
 W w=F(W,gtk_image_new_from_pixbuf,(W))(pix);
 V(g_object_unref,(W),(pix));
 size(w,pixels,pixels);return w;
}
static void brand_window(W w){
 V(gtk_window_set_icon,(W,W),(w,brand_pixbuf));
 V(gtk_window_set_wmclass,(W,const char*,const char*),(w,"ease-app-manager","ease-app-manager"));
}
W win(void){W w=F(W,gtk_window_new,(int))(0);brand_window(w);V(gtk_window_set_title,(W,const char*),(w,"Ease"));V(gtk_window_set_default_size,(W,int,int),(w,800,640));size(w,540,400);signal(w,"delete-event",closecb,NULL);return w;}
W box(int vertical,int spacing){return F(W,gtk_box_new,(int,int))(vertical,spacing);}
W label(const char*s){W w=F(W,gtk_label_new,(const char*))(s);alignleft(w);return w;}
W button(const char*s,int id){W w=F(W,gtk_button_new_with_label,(const char*))(s);signal(w,"clicked",clicked,(W)(intptr_t)id);return w;}
W entry(void){return F(W,gtk_search_entry_new,(void))();}
W combo(void){return F(W,gtk_combo_box_text_new,(void))();}
void icon_path(const char* path){
 W theme=F(W,gtk_icon_theme_get_default,(void))();
 V(gtk_icon_theme_append_search_path,(W,const char*),(theme,path));
 if(plasma_theme)V(gtk_icon_theme_append_search_path,(W,const char*),(plasma_theme,path));
}
void icon_plasma_theme(const char* name){
 if(!name||!*name)return;
 plasma_theme=F(W,gtk_icon_theme_new,(void))();
 V(gtk_icon_theme_set_custom_theme,(W,const char*),(plasma_theme,name));
}
W try_image(const char*s){
 if(!s||!*s)return NULL;
 W pix=NULL;
 if(s[0]=='/')pix=F(W,gdk_pixbuf_new_from_file_at_scale,(const char*,int,int,int,W))(s,32,32,1,NULL);
 else{
  W theme=F(W,gtk_icon_theme_get_default,(void))();
  pix=F(W,gtk_icon_theme_load_icon,(W,const char*,int,int,W))(theme,s,32,16,NULL);
  if(!pix&&plasma_theme)pix=F(W,gtk_icon_theme_load_icon,(W,const char*,int,int,W))(plasma_theme,s,32,16,NULL);
 }
 if(!pix)return NULL;
 int pw=F(int,gdk_pixbuf_get_width,(W))(pix),ph=F(int,gdk_pixbuf_get_height,(W))(pix);
 if(pw>32||ph>32){int d=pw>ph?pw:ph;int sw=pw*32/d,sh=ph*32/d;W scaled=F(W,gdk_pixbuf_scale_simple,(W,int,int,int))(pix,sw>0?sw:1,sh>0?sh:1,2);if(scaled){V(g_object_unref,(W),(pix));pix=scaled;}}
 W w=F(W,gtk_image_new_from_pixbuf,(W))(pix);V(g_object_unref,(W),(pix));size(w,36,36);return w;
}
W image(const char*s){W w=try_image(s);if(!w){w=F(W,gtk_image_new_from_icon_name,(const char*,int))("application-x-executable",1);V(gtk_image_set_pixel_size,(W,int),(w,32));size(w,36,36);}return w;}
W scroll(void){W w=F(W,gtk_scrolled_window_new,(W,W))(NULL,NULL);scrollpolicy(w);return w;}
W separator(void){return F(W,gtk_separator_new,(int))(0);}
W textview(const char*s){W w=F(W,gtk_text_view_new,(void))();W b=F(W,gtk_text_view_get_buffer,(W))(w);V(gtk_text_buffer_set_text,(W,const char*,int),(b,s,-1));V(gtk_text_view_set_editable,(W,int),(w,0));V(gtk_text_view_set_cursor_visible,(W,int),(w,0));V(gtk_text_view_set_monospace,(W,int),(w,1));V(gtk_text_view_set_wrap_mode,(W,int),(w,3));return w;}
W spinner(void){W w=F(W,gtk_spinner_new,(void))();V(gtk_spinner_start,(W),(w));return w;}
void add(W p,W c){V(gtk_container_add,(W,W),(p,c));}
void pack(W p,W c,int expand,int end){if(end){V(gtk_box_pack_end,(W,W,int,int,unsigned),(p,c,expand,expand,0));}else{V(gtk_box_pack_start,(W,W,int,int,unsigned),(p,c,expand,expand,0));}}
void margin(W w,int m){V(gtk_widget_set_margin_start,(W,int),(w,m));V(gtk_widget_set_margin_end,(W,int),(w,m));V(gtk_widget_set_margin_top,(W,int),(w,m));V(gtk_widget_set_margin_bottom,(W,int),(w,m));}
void size(W w,int x,int y){V(gtk_widget_set_size_request,(W,int,int),(w,x,y));}
void css(W w,const char*s){W ctx=F(W,gtk_widget_get_style_context,(W))(w);V(gtk_style_context_add_class,(W,const char*),(ctx,s));}
void uncss(W w,const char*s){W ctx=F(W,gtk_widget_get_style_context,(W))(w);V(gtk_style_context_remove_class,(W,const char*),(ctx,s));}
void text(W w,const char*s){V(gtk_label_set_text,(W,const char*),(w,s));}
void wrap(W w){V(gtk_label_set_line_wrap,(W,int),(w,1));V(gtk_label_set_line_wrap_mode,(W,int),(w,2));}
void alignleft(W w){V(gtk_label_set_xalign,(W,float),(w,0));V(gtk_label_set_yalign,(W,float),(w,.5));V(gtk_label_set_selectable,(W,int),(w,0));}
void sensitive(W w,int b){V(gtk_widget_set_sensitive,(W,int),(w,b));}
void show(W w){V(gtk_widget_show_all,(W),(w));}void destroy(W w){V(gtk_widget_destroy,(W),(w));}
typedef struct List{W data;struct List* next;struct List* prev;}List;
void clear(W w){List* l=F(List*,gtk_container_get_children,(W))(w);for(List* p=l;p;p=p->next)destroy(p->data);V(g_list_free,(W),(l));}
void comboadd(W w,const char*s){V(gtk_combo_box_text_append_text,(W,const char*),(w,s));}void comboset(W w,int i){V(gtk_combo_box_set_active,(W,int),(w,i));}int comboindex(W w){return F(int,gtk_combo_box_get_active,(W))(w);}
const char* entrytext(W w){return F(const char*,gtk_entry_get_text,(W))(w);}void entryplaceholder(W w,const char*s){V(gtk_entry_set_placeholder_text,(W,const char*),(w,s));}void connectchange(W w,int id){signal(w,"changed",clicked,(W)(intptr_t)id);}
void scrollpolicy(W w){V(gtk_scrolled_window_set_policy,(W,int,int),(w,2,1));}
void windowshow(W w){const char* styles=
".ease-root { background-color: @theme_base_color; }\n"
".ease-root entry:focus, .ease-installer-root entry:focus { border-color: #40876a; box-shadow: inset 0 0 0 1px #40876a; }\n"
".ease-root button:focus, .ease-installer-root button:focus { outline-color: #40876a; }\n"
".ease-manager-primary:active { background-color: #174633; }\n"
".ease-manager-header { padding: 12px 20px; border-bottom: 1px solid alpha(@theme_fg_color,0.10); background-color: @theme_base_color; }\n"
".ease-manager-brand { font-size: 20px; font-weight: 600; }\n"
".ease-manager-title { font-size: 22px; font-weight: 600; }\n"
".ease-manager-content { padding: 12px 20px 8px; }\n"
".ease-manager-caption { font-size: 12px; color: mix(@theme_fg_color,@theme_base_color,0.28); }\n"
".ease-manager-count { font-size: 12px; font-weight: 500; color: mix(@theme_fg_color,@theme_base_color,0.25);  }\n"
".ease-manager-toolbar entry, .ease-manager-toolbar button { min-height: 26px; padding: 4px 12px; border-radius: 8px; background-image: none; box-shadow: none; border: 1px solid alpha(@theme_fg_color,0.18); }\n"
".ease-manager-primary { background-image: none; background-color: #24664d; color: white; font-weight: 600; border: 1px solid #24664d; border-radius: 8px; text-shadow: none; box-shadow: none; min-height: 26px; padding: 6px 16px; }\n"
".ease-manager-primary:hover { background-color: #1b543f; }\n"
".ease-manager-primary:disabled { opacity: 0.45; }\n"
".ease-manager-secondary { background-image: none; box-shadow: none; }\n"
".ease-manager-list { border: 1px solid alpha(@theme_fg_color,0.13); border-radius: 8px; background-color: @theme_base_color; }\n"
".ease-manager-row { padding: 6px 12px; border-bottom: 1px solid alpha(@theme_fg_color,0.075); }\n"
".ease-manager-row:hover { background-color: alpha(@theme_fg_color,0.035); }\n"
".ease-manager-source { font-size: 13px; color: mix(@theme_fg_color,@theme_base_color,0.27); }\n"
".ease-manager-name { font-size: 14px; font-weight: 600; }\n"
".ease-manager-remove { min-height: 22px; min-width: 62px; font-size: 12px; padding: 4px 12px; border-radius: 8px; background-image: none; background-color: transparent; border: 1px solid transparent; box-shadow: none; }\n"
".ease-manager-remove:hover { background-color: alpha(@theme_fg_color,0.07); border-color: alpha(@theme_fg_color,0.15); }\n"
".ease-manager-remove:disabled { border-color: transparent; opacity: 0.55; }\n"
".ease-manager-empty { padding: 24px 12px; }\n"
".ease-manager-footer { padding: 8px 20px; border-top: 1px solid alpha(@theme_fg_color,0.08); }\n"

".ease-title { font-size: 30px; font-weight: 600; }\n"
".ease-brand { font-size: 23px; font-weight: 600; }\n"
".ease-section { font-size: 18px; font-weight: 600; }\n"
".ease-name { font-size: 15px; font-weight: 600; }\n"
".ease-muted { color: mix(@theme_fg_color,@theme_bg_color,0.28); }\n"
".ease-row { padding: 12px 8px; border-bottom: 1px solid alpha(@theme_fg_color,0.08); }\n"
".ease-panel { background-color: @theme_bg_color; border-radius: 12px; padding: 26px; }\n"
".ease-nav { background-color: @theme_bg_color; padding: 18px; }\n"
".ease-nav button { min-height: 34px; border-radius: 8px; background-image: none; background-color: transparent; box-shadow: none; border: 1px solid transparent; }\n"
".ease-nav button.ease-active { background-color: mix(@theme_bg_color,@theme_fg_color,0.10); font-weight: 600; }\n"
".ease-nav button:hover { background-color: mix(@theme_bg_color,@theme_fg_color,0.07); }\n"
".ease-row-action { min-height: 26px; border-radius: 8px; background-image: none; background-color: transparent; border: 1px solid alpha(@theme_fg_color,0.16); box-shadow: none; }\n"
".ease-row-action:hover { background-color: alpha(@theme_fg_color,0.06); }\n"
".ease-warning { color: #b36a12; font-weight: 600; }\n"
"button { padding: 8px 12px; }\n"
".ease-installer-root { background-color: @theme_base_color; color: @theme_fg_color; font-size: 14px; }\n"
".ease-installer-header { padding: 8px 16px; border-bottom: 1px solid alpha(@theme_fg_color,0.09); background-color: @theme_base_color; }\n"
".ease-installer-brand { font-weight: 600; font-size: 13px; }\n"
".ease-installer-title { font-size: 23px; font-weight: 600; color: @theme_fg_color; }\n"
".ease-installer-secondary { font-size: 14px; color: mix(@theme_fg_color,@theme_base_color,0.23); }\n"
".ease-fact-label { font-size: 12px; color: mix(@theme_fg_color,@theme_base_color,0.34); }\n"
".ease-fact-value { font-size: 15px; font-weight: 600; color: @theme_fg_color; }\n"
".ease-hero-icon { min-width: 48px; min-height: 48px; border-radius: 12px; background-color: mix(@theme_base_color,@theme_fg_color,0.065); color: @theme_fg_color; }\n"
".ease-icon-success { background-color: mix(@theme_base_color,#26865b,0.14); color: mix(@theme_fg_color,#26865b,0.7); }\n"
".ease-icon-warning { background-color: mix(@theme_base_color,#b97820,0.13); color: mix(@theme_fg_color,#b97820,0.7); }\n"
".ease-compat-icon { font-size: 19px; font-weight: 600; color: mix(@theme_fg_color,#26865b,0.6); }\n"
".ease-installer-card { background-color: mix(@theme_base_color,@theme_fg_color,0.035); border-radius: 8px; padding: 12px; border: 1px solid alpha(@theme_fg_color,0.09); }\n"
".ease-installer-card separator { background-color: alpha(@theme_fg_color,0.10); min-height: 1px; margin: 0; }\n"
".ease-installer-actions { padding-top: 12px; border-top: 1px solid alpha(@theme_fg_color,0.10); }\n"
".ease-installer-progress trough { min-height: 8px; border-radius: 4px; background-color: mix(@theme_base_color,@theme_fg_color,0.12); border: none; }\n"
".ease-installer-progress progress { min-height: 8px; border-radius: 4px; background-image: none; background-color: #24664d; border: none; }\n"
".ease-installer-primary { min-width: 112px; min-height: 28px; padding: 6px 16px; border-radius: 8px; background-image: none; background-color: #24664d; color: #ffffff; font-weight: 600; border: 1px solid #24664d; text-shadow: none; box-shadow: none; }\n"
".ease-installer-primary:hover { background-color: #1b543f; }\n"
".ease-installer-primary:active { background-color: #174633; }\n"
".ease-installer-primary.destructive-action { background-color: #b4232d; border-color: #b4232d; }\n"
".ease-installer-primary.destructive-action:hover { background-color: #951d25; border-color: #951d25; }\n"
".ease-installer-primary.destructive-action:active { background-color: #7f1720; border-color: #7f1720; }\n"
".ease-installer-secondary-button { min-width: 70px; min-height: 28px; padding: 6px 12px; border-radius: 8px; background-image: none; background-color: transparent; border: 1px solid alpha(@theme_fg_color,0.17); box-shadow: none; }\n"
".ease-installer-secondary-button:hover { background-color: alpha(@theme_fg_color,0.06); }\n"
".ease-installer-details { color: mix(@theme_fg_color,@theme_base_color,0.27); font-size: 13px; padding: 2px 0; }\n";W provider=F(W,gtk_css_provider_new,(void))();F(int,gtk_css_provider_load_from_data,(W,const char*,long,W))(provider,styles,-1,NULL);W screen=F(W,gtk_widget_get_screen,(W))(w);V(gtk_style_context_add_provider_for_screen,(W,W,unsigned),(screen,provider,600));V(g_object_unref,(W),(provider));show(w);}
int tick(void){int n=0;while(F(int,gtk_events_pending,(void))()&&n++<100)F(int,gtk_main_iteration_do,(int))(0);return n;}
int event(void){if(head==tail)return 0;int x=events[head];head=(head+1)%4096;return x;}int closing(void){int b=close_requested;close_requested=0;return b;}void closeok(void){}
char* choose(W w){W d=F(W,gtk_file_chooser_dialog_new,(const char*,W,int,const char*,...))("Open application file",w,0,"Cancel",-6,"Open",-3,NULL);char* p=NULL;if(F(int,gtk_dialog_run,(W))(d)==-3)p=F(char*,gtk_file_chooser_get_filename,(W))(d);destroy(d);return p;}
int confirm(W w,const char* title,const char* body,const char* yes){W d=F(W,gtk_message_dialog_new,(W,int,int,int,const char*,...))(w,3,2,0,"%s",title);F(void,gtk_message_dialog_format_secondary_text,(W,const char*,...))(d,"%s",body);F(W,gtk_dialog_add_button,(W,const char*,int))(d,"Cancel",-6);W action=F(W,gtk_dialog_add_button,(W,const char*,int))(d,yes,-3);css(action,"ease-installer-primary");if(strcmp(yes,"Remove")==0)css(action,"destructive-action");V(gtk_dialog_set_default_response,(W,int),(d,-6));int r=F(int,gtk_dialog_run,(W))(d);destroy(d);return r==-3;}
void message(W w,const char* title,const char* body){W d=F(W,gtk_message_dialog_new,(W,int,int,int,const char*,...))(w,3,0,1,"%s",title);F(void,gtk_message_dialog_format_secondary_text,(W,const char*,...))(d,"%s",body);F(int,gtk_dialog_run,(W))(d);destroy(d);}
void release(char*p){if(p)V(g_free,(W),(p));}
static void dropcb(W w,W ctx,int x,int y,W sel,unsigned info,unsigned time,W data){char** uris=F(char**,gtk_selection_data_get_uris,(W))(sel);int ok=0;if(uris&&uris[0]&&!uris[1]){if(dropped)release(dropped);dropped=F(char*,g_strdup,(const char*))(uris[0]);queue(9);ok=1;}if(uris)V(g_strfreev,(W),(uris));V(gtk_drag_finish,(W,int,int,unsigned),(ctx,ok,0,time));}
void setupdrop(W w){struct {char* target;unsigned flags;unsigned info;} target={"text/uri-list",0,0};V(gtk_drag_dest_set,(W,int,W,int,int),(w,7,&target,1,2));signal(w,"drag-data-received",dropcb,NULL);}char* droppath(void){char*p=dropped;dropped=NULL;return p;}
W installerwin(void){W w=F(W,gtk_window_new,(int))(0);brand_window(w);V(gtk_window_set_title,(W,const char*),(w,"Ease Installer"));V(gtk_window_set_default_size,(W,int,int),(w,520,-1));V(gtk_window_set_position,(W,int),(w,1));size(w,520,-1);signal(w,"delete-event",closecb,NULL);return w;}
void fit_installer(W w){V(gtk_window_resize,(W,int,int),(w,520,1));}
W expander(const char* title){W w=F(W,gtk_expander_new,(const char*))(title);V(gtk_expander_set_expanded,(W,int),(w,0));V(gtk_expander_set_spacing,(W,int),(w,6));V(gtk_expander_set_resize_toplevel,(W,int),(w,1));return w;}
W progressbar(void){W w=F(W,gtk_progress_bar_new,(void))();V(gtk_progress_bar_set_pulse_step,(W,double),(w,.045));return w;}
void pulse(W w){V(gtk_progress_bar_pulse,(W),(w));}
void fraction(W w,double f){V(gtk_progress_bar_set_fraction,(W,double),(w,f));}
void logupdate(W w,const char* s){W b=F(W,gtk_text_view_get_buffer,(W))(w);V(gtk_text_buffer_set_text,(W,const char*,int),(b,s,-1));}
void center(W w){V(gtk_widget_set_halign,(W,int),(w,3));}
void expandwidth(W w){V(gtk_widget_set_hexpand,(W,int),(w,1));}
void settitle(W w,const char* s){V(gtk_window_set_title,(W,const char*),(w,s));}

W symbol(const char* name,int pixels){W w=F(W,gtk_image_new_from_icon_name,(const char*,int))(name,1); V(gtk_image_set_pixel_size,(W,int),(w,pixels));return w;}
void top(W w){V(gtk_widget_set_valign,(W,int),(w,1));}
void homogeneous(W w){V(gtk_box_set_homogeneous,(W,int),(w,1));}

void ellipsize(W w){V(gtk_label_set_ellipsize,(W,int),(w,3));V(gtk_label_set_max_width_chars,(W,int),(w,1));}
void middle(W w){V(gtk_widget_set_valign,(W,int),(w,3));}
void tooltip(W w,const char* s){V(gtk_widget_set_tooltip_text,(W,const char*),(w,s));}
void entryset(W w,const char* s){V(gtk_entry_set_text,(W,const char*),(w,s));}

void connectsearch(W w,int id){signal(w,"search-changed",clicked,(W)(intptr_t)id);}
