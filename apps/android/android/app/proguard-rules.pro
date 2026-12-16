# R8 rules of the shell's release build (app/build.gradle). Capacitor's own consumer rules
# (node_modules/@capacitor/android/capacitor/proguard-rules.pro) keep every @CapacitorPlugin class with its
# @PluginMethod and callback methods, which the bridge finds by reflection; the manifest keeps the activities,
# receivers and the widget provider.

# The shell's own code, whole: it is small, so this costs little, and no reflection path of ours can be missed.
# The size win is in the libraries (AndroidX, Capacitor), which R8 still shrinks.
-keep class qinqin.shell.** { *; }

# Readable stack traces: file names and line numbers stay; mapping.txt maps the renamed library classes back.
-keepattributes SourceFile,LineNumberTable
-renamesourcefileattribute SourceFile
