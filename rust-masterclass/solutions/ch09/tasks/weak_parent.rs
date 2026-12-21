use std::cell::RefCell;
use std::rc::{Rc, Weak};

struct TreeNode {
    name: String,
    parent: Weak<RefCell<TreeNode>>,
    children: Vec<Rc<RefCell<TreeNode>>>,
}

fn add_child(parent: &Rc<RefCell<TreeNode>>, name: &str) -> Rc<RefCell<TreeNode>> {
    let child = Rc::new(RefCell::new(TreeNode {
        name: name.to_owned(),
        parent: Rc::downgrade(parent),
        children: Vec::new(),
    }));
    parent.borrow_mut().children.push(Rc::clone(&child));
    child
}

fn main() {
    let root = Rc::new(RefCell::new(TreeNode {
        name: "workspace".to_owned(),
        parent: Weak::new(),
        children: Vec::new(),
    }));
    let reports = add_child(&root, "reports");
    let parent_name = reports
        .borrow()
        .parent
        .upgrade()
        .map(|parent| parent.borrow().name.clone())
        .unwrap_or_else(|| "gone".to_owned());
    println!(
        "parent={parent_name} root_owners={}",
        Rc::strong_count(&root)
    );
}
