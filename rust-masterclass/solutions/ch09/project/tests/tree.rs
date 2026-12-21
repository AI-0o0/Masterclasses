use filesystem_tree::{
    NodeKind, TreeError, add_directory, add_file, child_names, parent_name, path, root,
};
use std::rc::Rc;

#[test]
fn child_owns_parent_link_weakly_and_reports_path() {
    let workspace = root("workspace").expect("valid root");
    let reports = add_directory(&workspace, "reports").expect("directory child");
    let daily = add_file(&reports, "daily.csv", 640).expect("file child");
    assert_eq!(Rc::strong_count(&workspace), 1);
    assert_eq!(parent_name(&daily).as_deref(), Some("reports"));
    assert_eq!(path(&daily), "/workspace/reports/daily.csv");
    assert_eq!(daily.borrow().kind(), NodeKind::File { size_bytes: 640 });
}

#[test]
fn rejects_duplicate_names_invalid_names_and_children_of_files() {
    let workspace = root("workspace").expect("valid root");
    add_directory(&workspace, "reports").expect("first directory");
    assert_eq!(
        add_file(&workspace, "reports", 10).unwrap_err(),
        TreeError::DuplicateName("reports".to_owned())
    );
    assert_eq!(root("bad/name").unwrap_err(), TreeError::InvalidName);
    let file = add_file(&workspace, "daily.csv", 10).expect("file");
    assert_eq!(
        add_directory(&file, "child").unwrap_err(),
        TreeError::ParentNotDirectory
    );
}

#[test]
fn child_listing_is_owned_and_keeps_insertion_order() {
    let workspace = root("workspace").expect("valid root");
    add_directory(&workspace, "archive").expect("archive");
    add_directory(&workspace, "reports").expect("reports");
    let names = child_names(&workspace);
    assert_eq!(names, ["archive", "reports"]);
    assert_eq!(path(&workspace), "/workspace");
}
