#include <gtk/gtk.h>
#include <webkit2/webkit2.h>
#include <jsc/jsc.h>
#include <stdlib.h>

extern void zareHandleMessage(char *message);

static GtkWidget *zare_window = NULL;
static WebKitWebView *zare_view = NULL;
static gboolean zare_ready = FALSE;
static gboolean zare_has_focus = FALSE;

static gboolean zare_mark_ready(gpointer data) {
	zare_ready = TRUE;
	return G_SOURCE_REMOVE;
}

static gboolean zare_on_focus_in(GtkWidget *widget, GdkEventFocus *event, gpointer data) {
	zare_has_focus = TRUE;
	return FALSE;
}

static gboolean zare_on_focus_out(GtkWidget *widget, GdkEventFocus *event, gpointer data) {
	if (zare_ready && zare_has_focus) {
		gtk_widget_destroy(widget);
	}
	return FALSE;
}

static gboolean zare_on_key_press(GtkWidget *widget, GdkEventKey *event, gpointer data) {
	if (event->keyval == GDK_KEY_Escape) {
		gtk_widget_destroy(widget);
		return TRUE;
	}
	return FALSE;
}

static gboolean zare_on_map(GtkWidget *widget, GdkEvent *event, gpointer data) {
	g_timeout_add(350, zare_mark_ready, NULL);
	return FALSE;
}

static void zare_on_script_message(WebKitUserContentManager *manager,
		WebKitJavascriptResult *result, gpointer data) {
	JSCValue *value = webkit_javascript_result_get_js_value(result);
	if (value == NULL) {
		return;
	}
	char *message = jsc_value_to_string(value);
	if (message != NULL) {
		zareHandleMessage(message);
		g_free(message);
	}
}

static gboolean zare_on_load_failed(WebKitWebView *view, WebKitLoadEvent event,
		const gchar *uri, GError *error, gpointer data) {
	g_printerr("zare: failed to load %s: %s\n", uri, error->message);
	return FALSE;
}

static void zare_on_destroy(GtkWidget *widget, gpointer data) {
	zare_window = NULL;
	zare_view = NULL;
	zare_ready = FALSE;
	zare_has_focus = FALSE;
	gtk_main_quit();
}

static gboolean zare_on_delete(GtkWidget *widget, GdkEvent *event, gpointer data) {
	gtk_widget_destroy(widget);
	return TRUE;
}

int zare_run(const char *uri, int width, int height) {
	if (!gtk_init_check(NULL, NULL)) {
		return 1;
	}

	zare_ready = FALSE;
	GtkWidget *window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	zare_window = window;
	gtk_window_set_title(GTK_WINDOW(window), "Zare");
	gtk_window_set_default_size(GTK_WINDOW(window), width, height);
	gtk_window_set_resizable(GTK_WINDOW(window), FALSE);
	gtk_window_set_decorated(GTK_WINDOW(window), FALSE);
	gtk_window_set_skip_taskbar_hint(GTK_WINDOW(window), TRUE);
	gtk_window_set_keep_above(GTK_WINDOW(window), TRUE);
	gtk_window_set_position(GTK_WINDOW(window), GTK_WIN_POS_CENTER);

	GdkScreen *screen = gtk_widget_get_screen(window);
	GdkVisual *visual = gdk_screen_get_rgba_visual(screen);
	if (visual != NULL && gdk_screen_is_composited(screen)) {
		gtk_widget_set_visual(window, visual);
	}
	gtk_widget_set_app_paintable(window, TRUE);

	WebKitUserContentManager *manager = webkit_user_content_manager_new();
	WebKitWebView *view = WEBKIT_WEB_VIEW(
		webkit_web_view_new_with_user_content_manager(manager));
	if (view == NULL) {
		gtk_widget_destroy(window);
		return 2;
	}
	zare_view = view;

	GdkRGBA transparent = {0.0, 0.0, 0.0, 0.0};
	webkit_web_view_set_background_color(view, &transparent);

	g_signal_connect(manager, "script-message-received::zare",
		G_CALLBACK(zare_on_script_message), NULL);
	webkit_user_content_manager_register_script_message_handler(manager, "zare");

	g_signal_connect(view, "load-failed", G_CALLBACK(zare_on_load_failed), NULL);
	g_signal_connect(window, "focus-in-event", G_CALLBACK(zare_on_focus_in), NULL);
	g_signal_connect(window, "focus-out-event", G_CALLBACK(zare_on_focus_out), NULL);
	g_signal_connect(window, "key-press-event", G_CALLBACK(zare_on_key_press), NULL);
	g_signal_connect(window, "map-event", G_CALLBACK(zare_on_map), NULL);
	g_signal_connect(window, "delete-event", G_CALLBACK(zare_on_delete), NULL);
	g_signal_connect(window, "destroy", G_CALLBACK(zare_on_destroy), NULL);

	gtk_container_add(GTK_CONTAINER(window), GTK_WIDGET(view));
	webkit_web_view_load_uri(view, uri);
	gtk_widget_show_all(window);
	gtk_window_present(GTK_WINDOW(window));
	gtk_main();
	return 0;
}

void zare_eval(const char *script) {
	if (zare_view != NULL) {
		webkit_web_view_evaluate_javascript(zare_view, script, -1, NULL, NULL,
			NULL, NULL, NULL);
	}
}

void zare_close(void) {
	if (zare_window != NULL) {
		gtk_widget_destroy(zare_window);
	}
}

void zare_set_clipboard(const char *text) {
	GtkClipboard *clipboard = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
	gtk_clipboard_set_text(clipboard, text, -1);
	gtk_clipboard_store(clipboard);
}
