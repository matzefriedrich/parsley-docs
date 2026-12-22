#!/bin/bash

# Array of package names
packages=("bootstrap" "features" "registration" "resolving" "types")  # Add more package names as needed

# Source repository, template, and output directories
repo_dir="../parsley"
template_dir="$(pwd)/gomarkdoc"
output_dir="./library/pkg"

for package in "${packages[@]}"; do
    echo "Generating documentation for package: $package"

    # Construct the package path and output file
    package_path="./pkg/$package"
    output_file="$output_dir/$package.md"

    # Invoke gomarkdoc from within the source repository, so that source links resolve correctly
    (cd "$repo_dir" && gomarkdoc "$package_path" \
        --template-file package="$template_dir/package.gotxt" \
        --template-file file="$template_dir/file.gotxt") > "$output_file"

    # Check if gomarkdoc was successful
    if [[ $? -eq 0 ]]; then
        echo "Documentation for $package generated successfully at $output_file"
    else
        echo "Failed to generate documentation for $package"
    fi
done
