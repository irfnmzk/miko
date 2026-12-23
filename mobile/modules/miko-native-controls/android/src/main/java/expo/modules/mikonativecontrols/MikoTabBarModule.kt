package expo.modules.mikonativecontrols

import android.content.Context
import android.view.ViewGroup
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.ComposeView
import androidx.compose.ui.platform.ViewCompositionStrategy
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import expo.modules.kotlin.AppContext
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition
import expo.modules.kotlin.viewevent.EventDispatcher
import expo.modules.kotlin.views.ExpoView

class MikoTabBarModule : Module() {
  override fun definition() = ModuleDefinition {
    Name("MikoTabBar")
    View(MikoTabBarView::class) {
      Prop("tabs") { view: MikoTabBarView, value: List<String> -> view.tabs = value }
      Prop("tabTitles") { view: MikoTabBarView, value: Map<String, String> ->
        view.tabTitles = value
      }
      Prop("selectedTab") { view: MikoTabBarView, value: String -> view.selectedTab = value }
      Prop("dark") { view: MikoTabBarView, value: Boolean -> view.dark = value }
      Prop("containerColor") { view: MikoTabBarView, value: Int -> view.containerColor = value }
      Prop("selectedColor") { view: MikoTabBarView, value: Int -> view.selectedColor = value }
      Prop("indicatorColor") { view: MikoTabBarView, value: Int -> view.indicatorColor = value }
      Prop("unselectedColor") { view: MikoTabBarView, value: Int ->
        view.unselectedColor = value
      }
      Events("onTabSelected")
    }
  }
}

class MikoTabBarView(context: Context, appContext: AppContext) : ExpoView(context, appContext) {
  override val shouldUseAndroidLayout = true

  private val onTabSelected by EventDispatcher()
  var tabs by mutableStateOf(listOf("bots", "tasks", "settings"))
  var tabTitles by mutableStateOf(emptyMap<String, String>())
  var selectedTab by mutableStateOf("bots")
  var dark by mutableStateOf(false)
  var containerColor by mutableStateOf(0)
  var selectedColor by mutableStateOf(0)
  var indicatorColor by mutableStateOf(0)
  var unselectedColor by mutableStateOf(0)

  override fun onMeasure(widthMeasureSpec: Int, heightMeasureSpec: Int) {
    if (!isAttachedToWindow) {
      setMeasuredDimension(
        MeasureSpec.getSize(widthMeasureSpec),
        MeasureSpec.getSize(heightMeasureSpec)
      )
      return
    }
    super.onMeasure(widthMeasureSpec, heightMeasureSpec)
  }

  override fun onLayout(changed: Boolean, left: Int, top: Int, right: Int, bottom: Int) {
    if (isAttachedToWindow) super.onLayout(changed, left, top, right, bottom)
  }

  override fun onAttachedToWindow() {
    super.onAttachedToWindow()
    requestLayout()
  }

  init {
    clipToPadding = false
    clipChildren = false
    addView(
      ComposeView(context).apply {
        clipChildren = false
        setViewCompositionStrategy(
          ViewCompositionStrategy.DisposeOnDetachedFromWindowOrReleasedFromPool
        )
        setContent {
          MaterialTheme(colorScheme = if (dark) darkColorScheme() else lightColorScheme()) {
            floatingTabs()
          }
        }
      },
      LayoutParams(ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.MATCH_PARENT)
    )
  }

  @Composable
  private fun floatingTabs() {
    Surface(
      modifier = Modifier.fillMaxSize().padding(8.dp),
      shape = CircleShape,
      color = Color(containerColor),
      shadowElevation = 6.dp,
    ) {
      Row(
        modifier = Modifier.fillMaxSize().selectableGroup(),
        verticalAlignment = Alignment.CenterVertically,
      ) {
        tabs.forEach { tab -> tabButton(tab) }
      }
    }
  }

  @Composable
  private fun androidx.compose.foundation.layout.RowScope.tabButton(tab: String) {
    val selected = selectedTab == tab
    Box(
      modifier = Modifier
        .weight(1f)
        .fillMaxHeight()
        .clip(CircleShape)
        .selectable(
          selected = selected,
          role = Role.Tab,
          onClick = { onTabSelected(mapOf("tab" to tab)) },
        )
        .semantics { contentDescription = tabTitles[tab] ?: tab }
        .padding(4.dp)
        .background(if (selected) Color(indicatorColor) else Color.Transparent, CircleShape),
      contentAlignment = Alignment.Center,
    ) {
      Icon(
        tabIcon(tab),
        contentDescription = null,
        modifier = Modifier.size(24.dp),
        tint = Color(if (selected) selectedColor else unselectedColor),
      )
    }
  }

  @Composable
  private fun tabIcon(tab: String) = painterResource(
    when (tab) {
      "bots" -> R.drawable.miko_bots
      "tasks" -> R.drawable.miko_tasks
      else -> R.drawable.miko_settings
    }
  )
}
