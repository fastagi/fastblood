package dev.fastblood;

import android.app.Activity;
import android.os.Build;
import android.os.Bundle;
import android.view.View;
import org.bloodlang.ui.BloodView;

/** Shows the app. Blood draws everything inside the view. */
public final class MainActivity extends Activity {
    static { System.loadLibrary("app"); }

    @Override protected void onCreate(Bundle saved) {
        super.onCreate(saved);
        if (Build.VERSION.SDK_INT >= 30) getWindow().setDecorFitsSystemWindows(false);
        else getWindow().getDecorView().setSystemUiVisibility(View.SYSTEM_UI_FLAG_LAYOUT_STABLE
            | View.SYSTEM_UI_FLAG_LAYOUT_FULLSCREEN | View.SYSTEM_UI_FLAG_LAYOUT_HIDE_NAVIGATION);
        BloodView view = new BloodView(this);
        view.setId(1); // Android restores the view's saved state by its ID.
        view.setDarkStatusBarIcons(true);
        setContentView(view);
    }
}
